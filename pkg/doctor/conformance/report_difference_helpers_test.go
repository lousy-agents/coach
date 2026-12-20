package conformance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// maxShownValue bounds how much of one value a difference line shows.
const maxShownValue = 200

// reportDifferences compares two reports byte for byte and, when they differ, names each differing location as an
// RFC 6901 JSON pointer. Equal JSON values written with different bytes still differ: nothing is normalized.
func reportDifferences(expected, actual []byte) []string {
	if bytes.Equal(expected, actual) {
		return nil
	}
	want, err := decodeJSONValue(expected)
	if err != nil {
		return []string{"expected.json is not valid JSON: " + err.Error()}
	}
	got, err := decodeJSONValue(actual)
	if err != nil {
		return []string{"the report is not valid JSON: " + err.Error()}
	}
	if differences := valueDifferences("", want, got); len(differences) > 0 {
		return differences
	}
	return []string{`at "": the same JSON value, written with different bytes; write expected.json as the runner encodes reports (see README.md)`}
}

func decodeJSONValue(raw []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return nil, errors.New("more than one JSON value")
	}
	return value, nil
}

func difference(pointer, want, got string) string {
	return fmt.Sprintf("at %q: expected %s, got %s", pointer, want, got)
}

func shown(value any) string {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return fmt.Sprintf("%v", value)
	}
	text := strings.TrimSuffix(buf.String(), "\n")
	if len(text) <= maxShownValue {
		return text
	}
	cut := maxShownValue
	for !utf8.ValidString(text[:cut]) {
		cut--
	}
	return text[:cut] + "..."
}
