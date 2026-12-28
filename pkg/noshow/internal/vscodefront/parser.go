package vscodefront

// maxDepth is how deep lists and mappings may nest. Far less is far more than anyone writes.
const maxDepth = 1000

// parser puts tokens together. It keeps nothing of what it reads, and gives it to the functions it is passed.
type parser struct {
	scanner *scanner
	// ahead holds the tokens read, of which the first used have been used.
	ahead []token
	used  int
	depth int
	// tooDeep is set once something nests deeper than maxDepth, and ends the reading.
	tooDeep bool
}

// valueKind says what a key's value is.
type valueKind int

const (
	isScalar valueKind = iota
	isList
	isMapping
)

// value is what a key or a list item gives. scalar is its text when it is a scalar.
type value struct {
	kind   valueKind
	scalar Scalar
}

// enter counts one more list or mapping inside another, and reports whether it may be read.
func (p *parser) enter() bool {
	p.depth++
	if p.depth > maxDepth {
		p.tooDeep, p.ahead, p.used = true, nil, 0
	}
	return !p.tooDeep
}

func (p *parser) leave() { p.depth-- }

// value reads the value that starts at the line at hand, which lies in something indented by indent, giving each item of a
// list to onItem.
func (p *parser) value(indent int, onItem func(Scalar)) value {
	p.skipSpace()
	switch p.afterIndentation(0).kind {
	case mapStart, listStart:
		p.skipIndentation()
		return p.flow(onItem)
	case dash:
		p.blockList(p.current().indent(), onItem)
		return value{kind: isList}
	}
	if p.startsMapping() {
		p.blockMapping(p.current().indent(), nil)
		return value{kind: isMapping}
	}
	return p.scalarValue(indent)
}

// scalarValue reads text, which goes on over the next lines when it has no quotes.
func (p *parser) scalarValue(indent int) value {
	p.skipIndentation()
	if p.current().kind != scalar {
		return value{}
	}
	return value{scalar: p.plainLines(p.advance(), indent)}
}
