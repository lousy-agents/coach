package vscodefront

// opensBlock reports a | or > that a block of lines follows: nothing but digits, + and - stand after it on its line, and
// perhaps a comment.
func (s *scanner) opensBlock() bool {
	at := s.pos + 1
	for c := s.at(at); '1' <= c && c <= '9' || c == '+' || c == '-'; c = s.at(at) {
		at++
	}
	for s.at(at) == ' ' || s.at(at) == '\t' {
		at++
	}
	return at >= len(s.text) || s.text[at] == '\n' || s.text[at] == '\r' || s.text[at] == '#'
}

// blockHeader reads the rest of the line of a | or >: a digit and a sign, in either order, and a comment. keep is the sign,
// or c when there is none.
func (s *scanner) blockHeader() (digit int, keep byte) {
	keep = 'c'
	for range 2 {
		switch c := s.at(s.pos); {
		case '1' <= c && c <= '9' && digit == 0:
			digit = int(c - '0')
		case (c == '-' || c == '+') && keep == 'c':
			keep = c
		default:
			continue
		}
		s.pos++
	}
	s.skipSpaces()
	if s.at(s.pos) == '#' {
		s.pos = s.endOfLine()
	}
	s.skipNewline()
	return digit, keep
}

// parentIndent is how deep what holds the block is indented: the key before it, or the dash of its list item.
func (s *scanner) parentIndent() int {
	switch s.last.kind {
	case colon:
		return s.before.column
	case dash:
		return s.last.column
	case documentStart:
		return -1
	}
	return 0
}
