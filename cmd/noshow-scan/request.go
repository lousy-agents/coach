package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/noshow"
)

const schemaVersion = "1"

// maxRequestBytes bounds what is read from stdin. It holds about a million ignored paths.
const maxRequestBytes = 64 << 20

// wireRequest is a request as schemas/1/request.schema.json describes it. A nil Ignored is one the caller left out.
type wireRequest struct {
	SchemaVersion string        `json:"schema_version"`
	Root          string        `json:"root"`
	Ignored       []string      `json:"ignored"`
	DisableIgnore bool          `json:"disable_ignore"`
	Limits        noshow.Limits `json:"limits"`
	Deadline      string        `json:"deadline"`
}

// request is a request that the command accepts.
type request struct {
	root     string
	ignore   noshow.IgnoreInput
	limits   noshow.Limits
	deadline time.Time
}

func readRequest(stdin io.Reader) (request, *failure) {
	body, err := io.ReadAll(io.LimitReader(stdin, maxRequestBytes+1))
	switch {
	case err != nil:
		return request{}, refused("stdin could not be read: " + err.Error())
	case len(body) > maxRequestBytes:
		return request{}, refused("the request is larger than 64 MiB")
	case !utf8.Valid(body):
		return request{}, refused("the request is not UTF-8")
	}
	wire, failed := decodeRequest(body)
	if failed != nil {
		return request{}, failed
	}
	return wire.accept()
}

// decodeRequest checks the schema version before anything else, so a request of a later version is refused for its
// version and not for a field that this one lacks.
func decodeRequest(body []byte) (wireRequest, *failure) {
	var members map[string]json.RawMessage
	if !json.Valid(body) || !bytes.HasPrefix(bytes.TrimSpace(body), []byte("{")) || json.Unmarshal(body, &members) != nil {
		return wireRequest{}, refused("stdin is not one JSON object")
	}
	var version string
	if err := json.Unmarshal(members["schema_version"], &version); err != nil {
		return wireRequest{}, refused("schema_version is missing or is not a string")
	}
	if version != schemaVersion {
		return wireRequest{}, refused("schema_version " + strconv.Quote(version) + " is not one this command reads")
	}
	if failed := checkMembers(body, "", reflect.TypeFor[wireRequest]()); failed != nil {
		return wireRequest{}, failed
	}
	if limits, given := members["limits"]; given {
		if failed := checkMembers(limits, "limits.", reflect.TypeFor[noshow.Limits]()); failed != nil {
			return wireRequest{}, failed
		}
	}
	var wire wireRequest
	if err := json.Unmarshal(body, &wire); err != nil {
		return wireRequest{}, refused("a field has the wrong type: " + wrongType(err))
	}
	return wire, nil
}

func wrongType(err error) string {
	var mismatch *json.UnmarshalTypeError
	if errors.As(err, &mismatch) {
		return mismatch.Field + " cannot be a " + mismatch.Value
	}
	return err.Error()
}

// checkMembers refuses a member that shape has no field for, or one given twice. encoding/json alone takes a name in
// any case and keeps the last of two, so a caller's mistake would pass for a request it did not write.
func checkMembers(object []byte, prefix string, shape reflect.Type) *failure {
	known := memberNames(shape)
	decoder := json.NewDecoder(bytes.NewReader(object))
	if opening, err := decoder.Token(); err != nil || opening != json.Delim('{') {
		return refused(strings.TrimSuffix(prefix, ".") + " is not a JSON object")
	}
	var seen []string
	for decoder.More() {
		token, err := decoder.Token()
		name, isName := token.(string)
		var value json.RawMessage
		switch {
		case err != nil || !isName || decoder.Decode(&value) != nil:
			return refused("stdin is not one JSON object")
		case !slices.Contains(known, name):
			return refused("unknown field " + strconv.Quote(prefix+name))
		case slices.Contains(seen, name):
			return refused("the field " + strconv.Quote(prefix+name) + " is given twice")
		case string(value) == "null":
			return refused("the field " + strconv.Quote(prefix+name) + " is null")
		}
		seen = append(seen, name)
	}
	return nil
}

func memberNames(shape reflect.Type) []string {
	names := make([]string, shape.NumField())
	for i := range names {
		names[i], _, _ = strings.Cut(shape.Field(i).Tag.Get("json"), ",")
	}
	return names
}

func (w wireRequest) accept() (request, *failure) {
	if !filepath.IsAbs(w.Root) {
		return request{}, refused("root is missing or is not an absolute path")
	}
	ignore, failed := w.ignoreInput()
	if failed != nil {
		return request{}, failed
	}
	if negative := negativeLimit(w.Limits); negative != "" {
		return request{}, refused("the limit " + negative + " is negative")
	}
	deadline, err := time.Parse(time.RFC3339, w.Deadline)
	if err != nil {
		return request{}, refused("deadline is missing or is not an RFC 3339 time")
	}
	return request{root: w.Root, ignore: ignore, limits: w.Limits, deadline: deadline}, nil
}

// ignoreInput passes noshow a matcher even for an empty list, since without one noshow reads the repository's own
// .gitignore files. A list that is left out is refused, so a caller that never asked git cannot pass for one whose
// git ignores nothing.
func (w wireRequest) ignoreInput() (noshow.IgnoreInput, *failure) {
	switch {
	case w.DisableIgnore && len(w.Ignored) > 0:
		return noshow.IgnoreInput{}, refused("ignored lists entries and disable_ignore is true")
	case w.DisableIgnore:
		return noshow.IgnoreInput{Disable: true}, nil
	case w.Ignored == nil:
		return noshow.IgnoreInput{}, refused("ignored is missing; send an empty list when git ignores nothing")
	}
	list, failed := newIgnoredList(w.Ignored)
	return noshow.IgnoreInput{Matcher: list}, failed
}

// ignoredList is git's ignored files and folders, as a noshow.IgnoreMatcher.
type ignoredList struct{ files, folders map[string]bool }

// newIgnoredList reads entries as `git ls-files -z --others --ignored --exclude-standard --directory` prints them:
// paths from the root, a folder's ending in "/".
func newIgnoredList(entries []string) (ignoredList, *failure) {
	list := ignoredList{files: map[string]bool{}, folders: map[string]bool{}}
	for i, entry := range entries {
		if entry == "./" {
			return ignoredList{}, refusedIgnoredRoot()
		}
		path, isFolder := strings.CutSuffix(entry, "/")
		if !fs.ValidPath(path) || path == "." || strings.ContainsRune(path, 0) {
			return ignoredList{}, refused("ignored[" + strconv.Itoa(i) + "] " + strconv.Quote(entry) + " is not a path below the root")
		}
		if isFolder {
			list.folders[path] = true
		} else {
			list.files[path] = true
		}
	}
	return list, nil
}

// Ignored reports a listed file or folder, and everything below a listed folder.
func (l ignoredList) Ignored(path string, isDir bool) bool {
	if isDir && l.folders[path] || !isDir && l.files[path] {
		return true
	}
	for end := strings.LastIndexByte(path, '/'); end > 0; end = strings.LastIndexByte(path, '/') {
		path = path[:end]
		if l.folders[path] {
			return true
		}
	}
	return false
}

// negativeLimit names the first negative limit, or "".
func negativeLimit(limits noshow.Limits) string {
	value := reflect.ValueOf(limits)
	for i, name := range memberNames(value.Type()) {
		if value.Field(i).Int() < 0 {
			return name
		}
	}
	return ""
}
