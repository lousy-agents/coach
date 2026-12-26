package claudefront

import (
	"bytes"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// Patterns yields the patterns that say which files a rule is for, as its paths key gives them: each string split at the
// commas outside braces, its braces written out, and a /** at the end of a pattern cut. It yields none when the rule is for
// every file, which it also is when every pattern is **.
func (k Keys) Patterns(tick func() bool, yield func(pattern string)) {
	limited := false
	k.eachPattern(tick, func(pattern string) { limited = limited || pattern != "**" })
	if limited {
		k.eachPattern(tick, yield)
	}
}

func (k Keys) eachPattern(tick func() bool, yield func(pattern string)) {
	expansion := braceExpansion{tick: tick, results: maxResults, characters: maxCharacters, yield: func(pattern string) {
		if pattern = strings.TrimSuffix(pattern, "/**"); pattern != "" {
			yield(pattern)
		}
	}}
	k.Strings("paths", func(text string, _ yamlblock.Span) bool {
		splitOutsideBraces([]byte(text), func(part []byte) bool {
			expansion.write(string(jstext.Trim(part)))
			return tick()
		})
		return tick()
	})
}

// splitOutsideBraces yields the parts of text between its commas that no brace is open at. A brace that closes more than was
// opened counts too, so no comma after it splits until another opens.
func splitOutsideBraces(text []byte, yield func(part []byte) bool) {
	open, start := 0, 0
	for i := braceOrComma(text, 0); i < len(text); i = braceOrComma(text, i+1) {
		switch {
		case text[i] == '{':
			open++
		case text[i] == '}':
			open--
		case open == 0:
			if !yield(text[start:i]) {
				return
			}
			start = i + 1
		}
	}
	yield(text[start:])
}

// braceOrComma returns where the next brace or comma stands at or after from, or where text ends.
func braceOrComma(text []byte, from int) int {
	if length := bytes.IndexAny(text[from:], "{},"); length >= 0 {
		return from + length
	}
	return len(text)
}
