package vscodefront

import "bytes"

// scanner takes a header apart into tokens, one at a time.
type scanner struct {
	text []byte
	tick func() bool
	pos  int
	// ticked is the place up to which mayGoOn has counted the text.
	ticked int
	// lineStart is where the line at hand starts; inLine is false until something of it was read.
	lineStart int
	inLine    bool
	// flowDepth counts the brackets and braces that are open, and hasColon marks a line that has the colon of a key.
	flowDepth int
	hasColon  bool
	// documents counts the starts of documents. Nothing is read past the line of the second.
	documents int
	// last and before are the last two tokens that say something.
	last, before token
	// failed marks a header that VS Code gives up on.
	failed bool
}

// next returns the next token, and endOfText at the end, after a second document starts, or once tick returns false.
func (s *scanner) next() token {
	for s.pos < len(s.text) && !s.failed && s.tick() {
		read := s.scanLine
		if s.inLine {
			read = s.scanContent
		} else if s.documents > 1 {
			break
		}
		if found, ok := read(); ok {
			s.remember(found)
			return found
		}
	}
	s.pos = len(s.text)
	return token{kind: endOfText, start: s.pos, end: s.pos}
}

func (s *scanner) remember(found token) {
	if !found.isSpace() {
		s.before, s.last = s.last, found
	}
}

func (s *scanner) at(offset int) byte {
	if offset < len(s.text) {
		return s.text[offset]
	}
	return 0
}

// token returns the token of kind from start to the place the scanner has come to.
func (s *scanner) token(kind tokenKind, start int) token {
	return token{kind: kind, start: start, end: s.pos, column: start - s.lineStart}
}

// isBlankAt reports white space or the end of the text at offset.
func (s *scanner) isBlankAt(offset int) bool {
	if offset >= len(s.text) {
		return true
	}
	return bytes.IndexByte([]byte(" \t\r\n"), s.text[offset]) >= 0
}

// mayGoOn calls tick once workPerTick bytes have been read since it last did, however few characters or lines they are,
// and goes to the end of the text when tick returns false.
func (s *scanner) mayGoOn() bool {
	if s.pos-s.ticked < workPerTick {
		return true
	}
	s.ticked = s.pos
	if s.tick() {
		return true
	}
	s.pos = len(s.text)
	return false
}

func (s *scanner) skipSpaces() {
	for s.pos < len(s.text) && (s.text[s.pos] == ' ' || s.text[s.pos] == '\t') && s.mayGoOn() {
		s.pos++
	}
}

func (s *scanner) endOfLine() int {
	end, _ := cutLine(s.text, s.pos)
	return end
}

// skipNewline goes past the end of a line at the place the scanner has come to, and reports whether one is there.
func (s *scanner) skipNewline() bool {
	length := newlineLength(s.text[s.pos:])
	s.pos += length
	if length > 0 {
		s.lineStart, s.inLine = s.pos, false
	}
	return length > 0
}
