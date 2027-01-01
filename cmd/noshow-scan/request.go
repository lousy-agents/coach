package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strconv"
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
