// Package jstext reads text as JavaScript does, which both Claude Code and VS Code are written in.
package jstext

import (
	"bytes"
	"unicode/utf8"
)

// IsSpace reports a character JavaScript's \s matches and its trim drops: the ASCII spaces, tab, line feed, vertical tab,
// form feed and carriage return, no-break space, the Unicode space separators, the line and paragraph separators and the
// byte-order mark.
func IsSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xA0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}

// Trim returns text without the white space at its ends.
func Trim(text []byte) []byte { return bytes.TrimFunc(text, IsSpace) }

// SpaceEnd returns where the white space that starts at from in text ends.
func SpaceEnd(text []byte, from int) int {
	for from < len(text) {
		r, size := utf8.DecodeRune(text[from:])
		if !IsSpace(r) {
			break
		}
		from += size
	}
	return from
}

// Length returns how many UTF-16 units JavaScript counts in text, each byte that is not valid UTF-8 as one.
func Length(text []byte) int {
	n := 0
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRune(text[i:])
		i += size
		n++
		if r > 0xFFFF {
			n++
		}
	}
	return n
}
