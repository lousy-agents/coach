package doctor

import (
	"bytes"
	"unicode/utf8"
)

// followsWhitespace reports whether the @ at start opens the text or follows a whitespace character.
func (s *tokenScan) followsWhitespace(start int) bool {
	if start == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRune(s.text[:start])
	return isImportSpace(r)
}

// startsPath reports whether a path starts at at: a character that is neither whitespace nor another @.
func startsPath(text []byte, at int) bool {
	if at >= len(text) {
		return false
	}
	r, _ := utf8.DecodeRune(text[at:])
	return r != '@' && !isImportSpace(r)
}

// pathEnd returns where the path that starts at from ends: at the first whitespace that is not a backslash's escaped
// space. A byte that is not valid UTF-8 is part of the path.
func pathEnd(text []byte, from int) int {
	end := from
	for end < len(text) {
		if text[end] == '\\' && end+1 < len(text) && text[end+1] == ' ' {
			end += 2
			continue
		}
		r, size := utf8.DecodeRune(text[end:])
		if isImportSpace(r) {
			break
		}
		end += size
	}
	return end
}

func isQuotedPath(path []byte) bool {
	return path[0] == '"' || path[0] == '\'' || path[0] == '`'
}

// unescapeSpaces returns path with each backslash and space read as a space; any other backslash stays (DR-4).
func unescapeSpaces(path []byte) []byte {
	return bytes.ReplaceAll(path, []byte(`\ `), []byte(" "))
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

// maxLineStartIndent is how many spaces may come before a token that still starts its line: fewer than CommonMark's
// four, which can make an indented code block (consensus panel round 12, Q25).
const maxLineStartIndent = 3

// startsLine reports whether the @ at start opens its line, after at most maxLineStartIndent spaces. A tab, or any
// other character before it, makes it mid-line.
func startsLine(text []byte, start int) bool {
	at := start
	for at > 0 && text[at-1] == ' ' && start-at <= maxLineStartIndent {
		at--
	}
	return start-at <= maxLineStartIndent && (at == 0 || text[at-1] == '\n')
}
