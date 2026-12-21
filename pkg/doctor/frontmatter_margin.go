package doctor

import "bytes"

// marginLine reads a line that starts at the left margin: a key, an item of a block list at the margin, or a line that
// makes the frontmatter something other than a mapping.
func (p *frontmatterParser) marginLine(start, end int) {
	line := p.text[start:end]
	switch {
	case isItemLine(line):
		p.marginItem(start, end)
	case bytes.HasPrefix(line, []byte("...")) || line[0] == '%':
		p.fail(start, ReasonDocumentMarker)
	default:
		p.keyLine(start, end)
	}
}

// marginItem reads "- item" at the margin, which YAML lets a key's block list use. Below a key the library does not
// read, it is part of that key's value and is skipped unread.
func (p *frontmatterParser) marginItem(start, end int) {
	switch {
	case p.current == "":
		p.fail(start, ReasonNotAMapping)
	case !p.reading:
	case !p.open:
		p.fail(start, ReasonNotAMapping)
	case p.itemIndent > 0:
		p.fail(start, ReasonIndentation)
	default:
		p.itemIndent = 0
		p.checkedItem(start, end)
	}
}

// checkedItem reads an item of a list the library reads, whose line may hold no control character.
func (p *frontmatterParser) checkedItem(start, end int) {
	if bad := p.controlByte(start, end); bad >= 0 {
		p.fail(bad, ReasonControlCharacter)
		return
	}
	p.item(start, end)
}
