package doctor

import (
	"strings"
	"unicode/utf8"
)

// repositoryText returns text as a string for the report, with each byte that does not start a valid UTF-8 sequence
// replaced by U+FFFD, as encoding/json and a Go range loop read it (AC-6.3).
func repositoryText(text []byte) string {
	if utf8.Valid(text) {
		return string(text)
	}
	var out strings.Builder
	for len(text) > 0 {
		r, size := utf8.DecodeRune(text)
		if r == utf8.RuneError && size == 1 {
			out.WriteRune(utf8.RuneError)
		} else {
			out.Write(text[:size])
		}
		text = text[size:]
	}
	return out.String()
}

// cutText returns s cut to at most limit bytes on a character boundary, and whether it was cut.
func cutText(s string, limit int) (string, bool) {
	if len(s) <= limit {
		return s, false
	}
	end := limit
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end], true
}
