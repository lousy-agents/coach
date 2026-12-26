package vscodefront

// brackets are the tokens of one character that open or close a list or mapping, or part its items.
var brackets = map[byte]tokenKind{'{': mapStart, '[': listStart, '}': mapEnd, ']': listEnd, ',': comma}

// scanContent reads the next token of the line at hand, its end included.
func (s *scanner) scanContent() (token, bool) {
	s.skipSpaces()
	start := s.pos
	if start == len(s.text) {
		return token{}, false
	}
	line := s.lineStart
	if s.skipNewline() {
		return token{kind: newline, start: start, end: s.pos, column: start - line}, true
	}
	switch c := s.text[start]; {
	case c == '#':
		s.pos = s.endOfLine()
		return s.token(comment, start), true
	case s.isBracket(c):
		s.pos++
		return s.token(brackets[c], start), true
	case c == '-' && s.isBlankAt(start+1):
		s.pos++
		return s.token(dash, start), true
	case c == ':' && s.isColon():
		s.pos++
		s.hasColon = s.hasColon || s.flowDepth == 0
		return s.token(colon, start), true
	case c == '\'' || c == '"':
		return s.quoted(c), true
	case (c == '|' || c == '>') && s.flowDepth == 0 && s.opensBlock():
		return s.block(c), true
	}
	return s.plain(), true
}

// isBracket reports a bracket, a brace or a comma that parts what it stands in, and counts what is open. One that closes
// nothing, or a comma outside them all, is text.
func (s *scanner) isBracket(c byte) bool {
	switch c {
	case '{', '[':
		s.flowDepth++
		return true
	case '}', ']':
		if s.flowDepth == 0 {
			return false
		}
		s.flowDepth--
		return true
	case ',':
		return s.flowDepth > 0
	}
	return false
}

// isColon reports a colon that ends a key: one before white space, the first of its line outside brackets, or, inside them,
// also one before a comma or a closing bracket, or right after quotes or brackets.
func (s *scanner) isColon() bool {
	return s.endsKey(s.pos) || s.flowDepth > 0 && (s.last.kind == scalar && !s.last.isPlain || s.last.kind == mapEnd || s.last.kind == listEnd)
}

func (s *scanner) endsKey(at int) bool {
	if s.flowDepth == 0 {
		return !s.hasColon && s.isBlankAt(at+1)
	}
	switch s.at(at + 1) {
	case ',', '}', ']':
		return true
	}
	return s.isBlankAt(at + 1)
}

// plain reads text with no quotes: up to the line's end, a key's colon, a comment after white space, or, between brackets, a
// comma or bracket.
func (s *scanner) plain() token {
	start, end := s.pos, s.pos
	for s.pos < len(s.text) && !s.endsPlain() {
		c := s.text[s.pos]
		s.pos++
		if c != ' ' && c != '\t' {
			end = s.pos
		}
		if (s.pos-start)%workPerTick == 0 && !s.tick() {
			break
		}
	}
	found := s.token(scalar, start)
	found.end, found.isPlain, found.text = end, true, s.text[start:end]
	return found
}

// workPerTick is how many bytes of one token are read between two calls of tick.
const workPerTick = 256

func (s *scanner) endsPlain() bool {
	switch c := s.text[s.pos]; c {
	case '\n', '\r':
		return true
	case ',', '{', '}', '[', ']':
		return s.flowDepth > 0
	case ':':
		return s.endsKey(s.pos)
	case '#':
		return s.text[s.pos-1] == ' ' || s.text[s.pos-1] == '\t'
	}
	return false
}
