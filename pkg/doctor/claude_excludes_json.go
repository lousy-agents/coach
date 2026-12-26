package doctor

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

// errNotObject is what reading settings that are not one JSON object gives.
var errNotObject = errors.New("doctor: not a JSON object")

// settingsExcludes is the claudeMdExcludes of a settings file.
type settingsExcludes struct {
	patterns []string
	// isSure is set when the file holds nothing else that Claude Code could refuse it for: no other key but a $schema that
	// is text (Claude Code 2.1.358; consensus panel round 26, Q4).
	isSure bool
}

// claudeMdExcludesIn returns the strings of the last claudeMdExcludes at the top of settings, or none when settings is
// not one JSON object, or the value is anything but a list of strings, as Claude Code then excludes nothing. It reads the
// text a token at a time, calling tick for each, and returns none once tick reports false.
func claudeMdExcludesIn(settings []byte, tick func() bool) settingsExcludes {
	reader := settingsReader{json: json.NewDecoder(bytes.NewReader(settings)), tick: tick}
	reader.json.UseNumber()
	excludes, err := reader.excludes()
	if err != nil {
		return settingsExcludes{}
	}
	if _, err := reader.json.Token(); err != io.EOF {
		return settingsExcludes{}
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
func (r settingsReader) excludes() (settingsExcludes, error) {
	if token, err := r.next(); err != nil || token != json.Delim('{') {
		return settingsExcludes{}, errors.Join(err, errNotObject)
	}
	var found settingsExcludes
	hasOtherKey, isSchemaText := false, true
	for r.json.More() {
		key, err := r.next()
		if err != nil {
			return settingsExcludes{}, err
		}
		value, err := r.value()
		if err != nil {
			return settingsExcludes{}, err
		}
		switch key {
		case "claudeMdExcludes":
			found.patterns = value.texts
		case "$schema":
			isSchemaText = value.isText
		default:
			hasOtherKey = true
		}
	}
	_, err := r.next()
	found.isSure = !hasOtherKey && isSchemaText
	return found, err
}
