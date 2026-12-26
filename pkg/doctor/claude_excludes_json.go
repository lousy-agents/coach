package doctor

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

// errNotStrings is what reading a value gives when it is not a list of strings.
var errNotStrings = errors.New("doctor: not a list of strings")

// claudeMdExcludesIn returns the strings of the last claudeMdExcludes at the top of settings, or none when settings is
// not one JSON object, or the value is anything but a list of strings, as Claude Code then excludes nothing. It reads the
// text a token at a time, calling tick for each, and returns none once tick reports false.
func claudeMdExcludesIn(settings []byte, tick func() bool) []string {
	reader := settingsReader{json: json.NewDecoder(bytes.NewReader(settings)), tick: tick}
	reader.json.UseNumber()
	excludes, err := reader.excludes()
	if err != nil {
		return nil
	}
	if _, err := reader.json.Token(); err != io.EOF {
		return nil
	}
	return excludes
}

type settingsReader struct {
	json *json.Decoder
	tick func() bool
}

func (r settingsReader) next() (json.Token, error) {
	if !r.tick() {
		return nil, errRunEnded
	}
	return r.json.Token()
}

// excludes reads the whole object.
func (r settingsReader) excludes() ([]string, error) {
	if token, err := r.next(); err != nil || token != json.Delim('{') {
		return nil, errors.Join(err, errNotStrings)
	}
	var found []string
	for r.json.More() {
		key, err := r.next()
		if err != nil {
			return nil, err
		}
		texts, err := r.strings()
		if err != nil && err != errNotStrings {
			return nil, err
		}
		if key == "claudeMdExcludes" {
			found = texts
		}
	}
	_, err := r.next()
	return found, err
}
