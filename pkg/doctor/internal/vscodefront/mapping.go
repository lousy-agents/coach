package vscodefront

// blockMapping reads the keys of a mapping with no braces, from the first on, giving each to onEntry when it is set. The keys
// are indented by indent, but for a first one that stands right after the dash of a list item.
func (p *parser) blockMapping(indent int, onEntry entryReader) {
	if !p.enter() {
		return
	}
	defer p.leave()
	p.mappingEntry(indent, onEntry)
	for {
		p.skipSpace()
		if p.current().kind == endOfText || p.current().indent() < indent || !p.startsMapping() {
			return
		}
		p.mappingEntry(indent, onEntry)
	}
}

// entryReader is told of each key of a mapping: it returns what takes the items of the key's list, and what takes the value.
type entryReader func(key token) (onItem func(Scalar), onValue func(value))

func (p *parser) mappingEntry(indent int, onEntry entryReader) {
	p.skipIndentation()
	key := p.advance()
	p.advance()
	var onItem func(Scalar)
	onValue := func(value) {}
	if onEntry != nil {
		onItem, onValue = onEntry(key)
	}
	onValue(p.mappingValue(indent, onItem))
}

// mappingValue reads the value of a key that is indented by indent, from right after its colon.
func (p *parser) mappingValue(indent int, onItem func(Scalar)) value {
	switch p.current().kind {
	case mapStart, listStart:
		return p.flow(onItem)
	case scalar:
		return value{scalar: p.plainLines(p.advance(), indent)}
	}
	p.skipSpace()
	next := p.current()
	isListAtKey := next.indent() == indent && p.afterIndentation(0).kind == dash
	if next.kind == endOfText || next.indent() <= indent && !isListAtKey {
		return value{}
	}
	return p.value(indent, onItem)
}
