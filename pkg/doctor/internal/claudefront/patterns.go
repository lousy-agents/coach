package claudefront

import "strings"

// Pattern is one pattern that says which files a rule is for.
type Pattern struct {
	// Text is the pattern as Claude Code matches it, and Whole what it was before a /** at its end was cut.
	Text, Whole string
	// Part is what the pattern was written as. Several come from one part when it holds braces.
	Part Part
}

// Patterns yields the patterns that say which files a rule is for, as its paths key gives them: each string split at the
// commas outside braces, its braces written out, and a /** at the end of a pattern cut. It yields none when the rule is for
// every file, which it also is when every pattern is **.
func (k Keys) Patterns(tick func() bool, yield func(pattern Pattern)) {
	limited := false
	k.eachPattern(tick, func(pattern Pattern) { limited = limited || pattern.Text != "**" })
	if limited {
		k.eachPattern(tick, yield)
	}
}

func (k Keys) eachPattern(tick func() bool, yield func(pattern Pattern)) {
	part := Part{}
	expansion := braceExpansion{tick: tick, results: maxResults, characters: maxCharacters, yield: func(pattern string) {
		if text := strings.TrimSuffix(pattern, "/**"); text != "" {
			yield(Pattern{Text: text, Whole: pattern, Part: part})
		}
	}}
	k.eachText("paths", func(text writtenText) bool {
		splitOutsideBraces(text.text, func(start, end int) bool {
			part = text.part(part.Number+1, start, end)
			expansion.write(trimmed(text.text[start:end]))
			return tick()
		})
		return tick()
	})
}

// splitOutsideBraces yields where the parts of text between its commas that no brace is open at start and end. A brace that
// closes more than was opened counts too, so no comma after it splits until another opens.
func splitOutsideBraces(text string, yield func(start, end int) bool) {
	open, start := 0, 0
	for i := braceOrComma(text, 0); i < len(text); i = braceOrComma(text, i+1) {
		switch {
		case text[i] == '{':
			open++
		case text[i] == '}':
			open--
		case open == 0:
			if !yield(start, i) {
				return
			}
			start = i + 1
		}
	}
	yield(start, len(text))
}

// braceOrComma returns where the next brace or comma stands at or after from, or where text ends.
func braceOrComma(text string, from int) int {
	if length := strings.IndexAny(text[from:], "{},"); length >= 0 {
		return from + length
	}
	return len(text)
}
