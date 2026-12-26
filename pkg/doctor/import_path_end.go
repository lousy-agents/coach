package doctor

import "unicode/utf8"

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
	if isImportSpace(r) {
		return 0
	}
	return size
}

// isImportSpace reports a character JavaScript's \s matches, which Claude Code's grammar reads as whitespace: the
// ASCII spaces, tab, line feed, vertical tab, form feed and carriage return, no-break space, the Unicode space
// separators, the line and paragraph separators and the byte-order mark.
func isImportSpace(r rune) bool {
	switch r {
	case '\t', '\n', '\v', '\f', '\r', ' ', 0xA0, 0x1680, 0x2028, 0x2029, 0x202F, 0x205F, 0x3000, 0xFEFF:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}
