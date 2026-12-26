package vscodefront

import "unicode/utf8"

// escaped is what each escape of one letter stands for. VS Code knows no \N, \L or \P.
var escaped = map[byte]string{
	'n': "\n", 't': "\t", '\\': "\\", '"': "\"", '/': "/", 'r': "\r", '0': "\x00", 'a': "\a", 'b': "\b", 'e': "\x1b", 'v': "\v",
	'f': "\f", ' ': " ", '_': "\u00a0",
}

// escape reads a backslash and what follows it. One that VS Code does not know stays as it is written.
func (s *scanner) escape(kept *keptText) {
	letter := s.at(s.pos + 1)
	switch {
	case newlineLength(s.text[s.pos+1:]) > 0:
		s.pos++
		s.skipLineEnd()
		s.skipSpaces()
	case letter == 'x', letter == 'u', letter == 'U':
		s.codePoint(letter, kept)
	case escaped[letter] != "":
		kept.add([]byte(escaped[letter])...)
		s.pos += 2
	default:
		kept.add('\\')
		s.pos++
		_, size := utf8.DecodeRune(s.text[s.pos:])
		kept.add(s.text[s.pos : s.pos+size]...)
		s.pos += size
	}
}
