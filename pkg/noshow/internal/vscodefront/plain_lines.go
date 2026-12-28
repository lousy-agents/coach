package vscodefront

import "bytes"

// Scalar is a piece of text that the header holds: what it says, and where it is written in the header.
type Scalar struct {
	Text       []byte
	Start, End int
	// IsPlain marks text with no quotes.
	IsPlain bool
}

func scalarOf(t token) Scalar {
	return Scalar{Text: t.text, Start: t.start, End: t.end, IsPlain: t.isPlain}
}

// plainLines reads the lines that go on with the plain text first: those indented deeper than indent that are no key. A line
// that starts with a dash goes on with it too.
func (p *parser) plainLines(first token, indent int) Scalar {
	read := scalarOf(first)
	if !first.isPlain {
		return read
	}
	var kept keptText
	for {
		used, blank, ok := p.nextPlainLine(indent)
		if !ok {
			return read
		}
		if kept == nil {
			kept = bytes.Clone(read.Text)
		}
		p.use(used)
		kept.addLineEnds(blank)
		read.End = p.plainLine(&kept)
		read.Text = kept
	}
}

// plainLine adds the text of the line at hand to kept and returns where it ends. A dash that starts it is text too.
func (p *parser) plainLine(kept *keptText) int {
	line := p.advance()
	if line.kind == dash {
		kept.add('-')
		if p.current().kind != scalar {
			return line.end
		}
		kept.add(' ')
		line = p.advance()
	}
	kept.add(line.text...)
	return line.end
}

// nextPlainLine looks for a line that goes on with plain text. It returns how many tokens stand before that line's text and
// how many of them are blank lines.
func (p *parser) nextPlainLine(indent int) (used, blank int, ok bool) {
	if p.current().kind != newline {
		return 0, 0, false
	}
	for used = 1; ; used++ {
		line := p.peek(used)
		if line.kind == indentation {
			used++
		}
		if p.peek(used).kind != newline {
			return used, blank, line.indent() > indent && p.goesOn(used)
		}
		blank++
	}
}

// goesOn reports whether the token n past the one at hand is text or a dash, and no key.
func (p *parser) goesOn(n int) bool {
	kind := p.peek(n).kind
	return kind == dash || kind == scalar && p.peek(n+1).kind != colon
}
