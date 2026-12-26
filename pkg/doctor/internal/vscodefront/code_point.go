package vscodefront

import (
	"unicode/utf16"
	"unicode/utf8"
)

var escapeDigits = map[byte]int{'x': 2, 'u': 4, 'U': 8}

// codePoint reads \x, \u or \U and its digits. VS Code reads as many of them as are digits, when there is at least one, and
// goes past the rest. One past the last code point makes it give up on the whole file.
func (s *scanner) codePoint(letter byte, kept *keptText) {
	digits := s.text[s.pos+2 : min(s.pos+2+escapeDigits[letter], len(s.text))]
	r, found := rune(0), 0
	for found < len(digits) && hexValue(digits[found]) >= 0 {
		r = r<<4 | hexValue(digits[found])
		found++
	}
	if len(digits) < escapeDigits[letter] || found == 0 {
		kept.add('\\', letter)
		s.pos += 2
		return
	}
	s.pos += 2 + len(digits)
	if r < 0 || r > utf8.MaxRune {
		s.failed = true
		return
	}
	if utf16.IsSurrogate(r) {
		r = s.secondHalf(r)
	}
	kept.add(utf8.AppendRune(nil, r)...)
}

// secondHalf joins half of a surrogate pair with the half in the escape after it.
func (s *scanner) secondHalf(first rune) rune {
	next := s.text[s.pos:]
	if len(next) < 6 || next[0] != '\\' || next[1] != 'u' {
		return utf8.RuneError
	}
	second := rune(0)
	for _, digit := range next[2:6] {
		second = second<<4 | max(hexValue(digit), 0)
	}
	joined := utf16.DecodeRune(first, second)
	if joined != utf8.RuneError {
		s.pos += 6
	}
	return joined
}

func hexValue(c byte) rune {
	switch {
	case '0' <= c && c <= '9':
		return rune(c - '0')
	case 'a' <= c && c <= 'f':
		return rune(c-'a') + 10
	case 'A' <= c && c <= 'F':
		return rune(c-'A') + 10
	}
	return -1
}
