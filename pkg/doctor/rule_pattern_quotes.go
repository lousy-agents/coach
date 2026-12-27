package doctor

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// hasOuterQuote reports one of the quotes that open or close at an end of pattern, where it was meant to go around patterns.
// A name can hold them too: a folder can have a pair of them around its name, and an apostrophe can end one.
func hasOuterQuote(pattern, opening, closing string) bool {
	first, firstSize := utf8.DecodeRuneInString(pattern)
	last, lastSize := utf8.DecodeLastRuneInString(pattern)
	quotes := opening + closing
	switch {
	case strings.ContainsRune(quotes, first):
		folder, _, isFolder := strings.Cut(pattern[firstSize:], "/")
		return !isFolder || !isCurly(first) || !strings.ContainsAny(folder, closing)
	case !strings.ContainsRune(quotes, last):
		return false
	}
	rest := pattern[:len(pattern)-lastSize]
	before, _ := utf8.DecodeLastRuneInString(rest)
	if (last == '\'' || last == '’') && !strings.ContainsAny(rest, opening) && isLetterOrDigit(before) {
		return false
	}
	name := strings.LastIndexByte(rest, '/')
	return name < 0 || !isCurly(last) || !strings.ContainsAny(rest[name:], opening)
}

func isCurly(quote rune) bool { return quote > unicode.MaxASCII }
