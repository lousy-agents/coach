package doctor

import "bytes"

// isRule reports a thematic break: three or more of one of *, - and _, with spaces and tabs between them, and nothing
// else. It is asked again after each list marker the line starts with, so it keeps where the line first held anything
// else, which is read once however many markers there are.
func (l *markdownLine) isRule() bool {
	text := l.rest()
	if l.ink < l.noRuleBefore || len(text) == 0 || bytes.IndexByte([]byte("*-_"), text[0]) < 0 {
		return false
	}
	marks := 0
	for i, c := range text {
		switch {
		case c == text[0]:
			marks++
		case !isSpaceOrTab(c):
			l.noRuleBefore = l.ink + i
			return false
		}
	}
	return marks >= 3
}
