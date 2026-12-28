package vscodefront

// peek returns the token that is n past the one at hand.
func (p *parser) peek(n int) token {
	for len(p.ahead)-p.used <= n {
		if p.tooDeep {
			return token{kind: endOfText}
		}
		p.ahead = append(p.ahead, p.scanner.next())
	}
	return p.ahead[p.used+n]
}

func (p *parser) current() token { return p.peek(0) }

// advance uses the token at hand, and stays at the end of the text.
func (p *parser) advance() token {
	used := p.current()
	if used.kind != endOfText {
		p.use(1)
	}
	return used
}

// use goes past the next n tokens, all read already. The memory of tokens is used again once none is ahead.
func (p *parser) use(n int) {
	if p.used += n; p.used == len(p.ahead) {
		p.ahead, p.used = p.ahead[:0], 0
	}
}

// skipSpace goes past blank lines, comments and the indentation of either.
func (p *parser) skipSpace() {
	for {
		switch p.current().kind {
		case newline, comment:
		case indentation:
			if next := p.peek(1).kind; next != newline && next != comment && next != endOfText {
				return
			}
		default:
			return
		}
		p.advance()
	}
}

// skipIndentation goes past the indentation of the line at hand.
func (p *parser) skipIndentation() {
	if p.current().kind == indentation {
		p.advance()
	}
}

// afterIndentation returns the first token of the line at hand that is not its indentation.
func (p *parser) afterIndentation(n int) token {
	if p.current().kind == indentation {
		n++
	}
	return p.peek(n)
}

func (p *parser) startsMapping() bool {
	return p.afterIndentation(0).kind == scalar && p.afterIndentation(1).kind == colon
}
