package doctor

import "unicode/utf8"

// simpleEscapes maps the character after a backslash to what YAML's double-quoted escape stands for.
var simpleEscapes = map[byte]string{
	'0': "\x00", 'a': "\a", 'b': "\b", 't': "\t", '\t': "\t", 'n': "\n", 'v': "\v", 'f': "\f", 'r': "\r", 'e': "\x1b",
	' ': " ", '"': "\"", '/': "/", '\\': "\\", 'N': "\u0085", '_': "\u00a0", 'L': "\u2028", 'P': "\u2029",
}

// hexEscapeDigits gives how many hex digits follow \x, \u and \U.
var hexEscapeDigits = map[byte]int{'x': 2, 'u': 4, 'U': 8}

// decodeEscape decodes the escape that after, the bytes right after a backslash, starts, adds its UTF-8 bytes to kept,
// and returns how many bytes of after it used. A \x, \u or \U escape names a code point; one that names a surrogate or
// a value past U+10FFFF is not valid.
func decodeEscape(after []byte, kept *keptBytes) (int, bool) {
	if simple, found := simpleEscapes[after[0]]; found {
		kept.addString(simple)
		return 1, true
	}
	digits, found := hexEscapeDigits[after[0]]
	if !found || len(after) < 1+digits {
		return 0, false
	}
	r, ok := hexValue(after[1 : 1+digits])
	if !ok || !utf8.ValidRune(r) {
		return 0, false
	}
	var encoded [utf8.UTFMax]byte
	for _, c := range encoded[:utf8.EncodeRune(encoded[:], r)] {
		kept.add(c)
	}
	return 1 + digits, true
}

func hexValue(digits []byte) (rune, bool) {
	var r rune
	for _, c := range digits {
		var value byte
		switch {
		case isDigit(c):
			value = c - '0'
		case 'a' <= c && c <= 'f':
			value = c - 'a' + 10
		case 'A' <= c && c <= 'F':
			value = c - 'A' + 10
		default:
			return 0, false
		}
		r = r<<4 | rune(value)
	}
	return r, true
}
