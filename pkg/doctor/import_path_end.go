package doctor

import (
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// pathEnd returns where the path that starts at from ends: at the first white space or backslash, though a backslash and
// a space are part of it. A byte that is not valid UTF-8 is part of the path.
func pathEnd(text []byte, from int) int {
	end := from
	for end < len(text) {
		size := pathStep(text[end:])
		if size == 0 {
			break
		}
		end += size
	}
	return end
}

// pathStep returns how much of a path text starts with: one character, or a backslash and a space, or 0 when it ends
// here.
func pathStep(text []byte) int {
	if text[0] == '\\' {
		if len(text) > 1 && text[1] == ' ' {
			return 2
		}
		return 0
	}
	r, size := utf8.DecodeRune(text)
	if jstext.IsSpace(r) {
		return 0
	}
	return size
}
