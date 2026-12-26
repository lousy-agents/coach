package vscodefront

// flowMapping reads a mapping in braces, giving each key to onEntry when it is set. It ends at the first thing that is no
// key.
func (p *parser) flowMapping(onEntry entryReader) {
	p.advance()
	for p.skipFlowSpace(); p.current().kind == scalar; p.skipFlowSpace() {
		key := p.flowScalar()
		var onItem func(Scalar)
		onValue := func(value) {}
		if onEntry != nil {
			onItem, onValue = onEntry(token{isPlain: key.IsPlain, text: key.Text, start: key.Start, end: key.End})
		}
		p.skipFlowSpace()
		read := value{}
		if p.current().kind == colon {
			p.advance()
			p.skipFlowSpace()
			read = p.flowValue(onItem)
		}
		onValue(read)
		p.skipComma()
	}
	if p.current().kind == mapEnd {
		p.advance()
	}
}

func (p *parser) flowValue(onItem func(Scalar)) value {
	switch p.current().kind {
	case mapStart, listStart:
		return p.flow(onItem)
	case scalar:
		return value{scalar: p.flowScalar()}
	}
	return value{}
}
