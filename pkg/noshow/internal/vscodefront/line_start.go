package vscodefront

import "bytes"

// scanLine reads what a line starts with: its indentation, or what only a line's start can hold.
func (s *scanner) scanLine() (token, bool) {
	if s.pos == s.lineStart {
		s.hasColon = false
		if found, ok := s.lineOpening(); ok {
			return found, true
		}
	}
	s.inLine = true
	if s.at(s.pos) == '%' {
		s.pos = s.endOfLine()
		return token{}, false
	}
	return s.scanContent()
}

// lineOpening reads the indentation of a line, or the start or end of a document.
func (s *scanner) lineOpening() (token, bool) {
	start := s.pos
	s.skipSpaces()
	if s.pos > start {
		return s.token(indentation, start), true
	}
	kind := s.documentMark()
	if kind == endOfText {
		return token{}, false
	}
	if kind == documentStart {
		s.documents++
	}
	s.pos += 3
	s.inLine = true
	return s.token(kind, start), true
}

// documentMark reports the start or end of a document at the start of a line, and endOfText for anything else.
func (s *scanner) documentMark() tokenKind {
	if !s.isBlankAt(s.pos + 3) {
		return endOfText
	}
	switch {
	case bytes.HasPrefix(s.text[s.pos:], []byte("---")):
		return documentStart
	case bytes.HasPrefix(s.text[s.pos:], []byte("...")):
		return documentEnd
	}
	return endOfText
}
