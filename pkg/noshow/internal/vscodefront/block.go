package vscodefront

// block reads the lines after a | or >, for as long as they are indented deeper than what holds them.
func (s *scanner) block(style byte) token {
	start, column := s.pos, s.pos-s.lineStart
	reading := blockReading{scanner: s, parent: s.parentIndent()}
	s.pos++
	digit, keep := s.blockHeader()
	if digit > 0 {
		reading.indent = digit + reading.parent
	}
	reading.lines = blockLines{isFolded: style == '>', keep: keep}
	for s.pos < len(s.text) && s.tick() && reading.line() {
	}
	s.lineStart, s.inLine = s.pos, false
	return token{kind: scalar, start: start, end: s.pos, column: column, text: reading.lines.ended()}
}

// blockReading reads the lines of one block. parent is how deep what holds the block is indented, and indent how deep the
// block's own lines are, 0 until the first that is not blank says so.
type blockReading struct {
	*scanner
	lines          blockLines
	parent, indent int
}

// line reads one line, and reports false when it is not part of the block.
func (r *blockReading) line() bool {
	spaces, end := r.countSpaces(), r.endOfLine()
	isBlank := r.pos+spaces == end
	switch {
	case isBlank && r.indent == 0:
		r.lines.add(nil)
	case isBlank:
		r.lines.add(r.text[min(r.pos+r.indent, end):end])
	case r.indent == 0 && spaces <= r.parent, spaces < r.indent:
		return false
	default:
		if r.indent == 0 {
			r.indent = spaces
		}
		r.lines.add(r.text[r.pos+r.indent : end])
	}
	r.pos = end
	r.skipNewline()
	return true
}

func (s *scanner) countSpaces() int {
	at := s.pos
	for s.at(at) == ' ' {
		at++
	}
	return at - s.pos
}
