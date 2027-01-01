package vscodefront

// flow reads a list in brackets or a mapping in braces, giving each item of a list to onItem.
func (p *parser) flow(onItem func(Scalar)) value {
	if !p.enter() {
		return value{}
	}
	defer p.leave()
	if p.current().kind == mapStart {
		p.flowMapping(nil)
		return value{kind: isMapping}
	}
	p.advance()
	for p.skipFlowSpace(); p.current().kind != listEnd && p.current().kind != endOfText; p.skipFlowSpace() {
		switch p.current().kind {
		case mapStart, listStart:
			p.flow(nil)
		case scalar:
			if item := p.flowScalar(); onItem != nil {
				onItem(item)
			}
		default:
			p.advance()
			continue
		}
		p.skipComma()
	}
	p.advance()
	return value{kind: isList}
}

func (p *parser) skipComma() {
	p.skipFlowSpace()
	if p.current().kind == comma {
		p.advance()
	}
}

func (p *parser) skipFlowSpace() {
	for p.current().isSpace() {
		p.advance()
	}
}
