package reviewrecords

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Hit is one place that holds private data. It never carries the value.
type Hit struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
}

// ownValues are private values no pattern could recognise, in lower case, by the kind a hit on them gets.
type ownValues map[string][]string

type scanner struct {
	own  ownValues
	hits []Hit
}

// scan finds private data in every string and key of a JSON document, sorted by place.
func scan(data []byte, own ownValues) ([]Hit, error) {
	var document any
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("scan for private data: %w", err)
	}
	s := scanner{own: own}
	s.walk(document, "")
	slices.SortFunc(s.hits, func(a, b Hit) int { return strings.Compare(a.Path+" "+a.Kind, b.Path+" "+b.Kind) })
	return slices.Compact(s.hits), nil
}

func (s *scanner) walk(value any, path string) {
	switch value := value.(type) {
	case map[string]any:
		for key, child := range value {
			if s.text(key, path) {
				key = "?"
			}
			s.walk(child, path+"/"+key)
		}
	case []any:
		for i, child := range value {
			s.walk(child, fmt.Sprintf("%s/%d", path, i))
		}
	case string:
		s.text(value, path)
	}
}

// text reports whether it found anything. It reads the text as it is and with its encodings undone, because either can
// hide what the other shows.
func (s *scanner) text(text, path string) bool {
	before := len(s.hits)
	for _, form := range []string{text, plain(text)} {
		for _, kind := range append(privateKinds(form), s.own.kinds(form)...) {
			s.hits = append(s.hits, Hit{Kind: kind, Path: path})
		}
	}
	return len(s.hits) > before
}

func (o ownValues) kinds(text string) []string {
	var kinds []string
	lower := strings.ToLower(text)
	for kind, values := range o {
		if slices.ContainsFunc(values, func(value string) bool { return strings.Contains(lower, value) }) {
			kinds = append(kinds, kind)
		}
	}
	return kinds
}

var (
	terminalCode  = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
	unicodeEscape = regexp.MustCompile(`\\+u[0-9A-Fa-f]{4}`)
	blankEscape   = regexp.MustCompile(`\\+[nrt]`)
	percentEscape = regexp.MustCompile(`%[0-9A-Fa-f]{2}`)
)

// plain undoes terminal colours, JSON escapes and percent encoding, anywhere in the text.
func plain(text string) string {
	text = terminalCode.ReplaceAllString(text, " ")
	text = unicodeEscape.ReplaceAllStringFunc(text, func(escape string) string {
		code, _ := strconv.ParseUint(escape[len(escape)-4:], 16, 32)
		return string(rune(code))
	})
	text = blankEscape.ReplaceAllString(text, " ")
	return percentEscape.ReplaceAllStringFunc(text, func(escape string) string {
		code, _ := strconv.ParseUint(escape[1:], 16, 8)
		return string([]byte{byte(code)})
	})
}
