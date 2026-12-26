package claudefront

import (
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// braces is a pattern taken apart at its first braces.
type braces struct {
	before, after string
	choices       []string
}

// size is how many characters the pattern's results take.
func (b braces) size() int {
	n := len(b.choices) * (len(b.before) + len(b.after) + 1)
	for _, choice := range b.choices {
		n += len(choice)
	}
	return n
}

// firstBraces takes pattern apart at its first opening brace and the one that closes it. It reports false when there is
// none, when nothing closes it, or when nothing stands between the two.
func firstBraces(pattern string) (braces, bool) {
	open := strings.IndexByte(pattern, '{')
	if open < 0 {
		return braces{}, false
	}
	found := braces{before: pattern[:open]}
	depth, start := 0, open+1
	for i := open; i < len(pattern); i++ {
		switch pattern[i] {
		case '{':
			depth++
		case '}':
			depth--
		case ',':
			if depth == 1 {
				found.choices = append(found.choices, trimmed(pattern[start:i]))
				start = i + 1
			}
		}
		if depth == 0 {
			found.choices = append(found.choices, trimmed(pattern[start:i]))
			found.after = pattern[i+1:]
			return found, i > open+1
		}
	}
	return braces{}, false
}

// written is the braces themselves as pattern, which they were taken from, has them.
func (b braces) written(pattern string) string {
	return pattern[len(b.before) : len(pattern)-len(b.after)]
}

func trimmed(text string) string { return strings.TrimFunc(text, jstext.IsSpace) }
