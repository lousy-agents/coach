package vscodefront

// blockList reads the items of a list with no brackets, whose dashes are indented by indent. Only the first dash may stand
// after something else on its line.
func (p *parser) blockList(indent int, onItem func(Scalar)) {
	if !p.enter() {
		return
	}
	defer p.leave()
	for isFirst := true; ; isFirst = false {
		p.skipSpace()
		at := p.current().indent()
		if isFirst && p.current().kind == dash {
			at = p.current().column
		}
		if p.current().kind == endOfText || at < indent || p.afterIndentation(0).kind != dash {
			return
		}
		p.skipIndentation()
		p.advance()
		if item := p.listItem(indent); item.kind == isScalar && onItem != nil {
			onItem(item.scalar)
		}
	}
}

// listItem reads the item of a list whose dashes are indented by indent, from right after its dash.
func (p *parser) listItem(indent int) value {
	switch next := p.current(); next.kind {
	case mapStart, listStart:
		return p.flow(nil)
	case dash:
		p.blockList(next.column, nil)
		return value{kind: isList}
	case scalar:
		if p.peek(1).kind == colon {
			p.blockMapping(next.column, nil)
			return value{kind: isMapping}
		}
		return p.scalarValue(indent)
	}
	p.skipSpace()
	if p.current().kind == endOfText || p.current().indent() <= indent {
		return value{}
	}
	return p.value(indent, nil)
}
