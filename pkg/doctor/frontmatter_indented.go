package doctor

import "bytes"

// indentedLine reads a line indented by indent spaces. Below a key the library skips, it is part of that key's value;
// below one the library reads, it may only be an item of the key's block list.
func (p *frontmatterParser) indentedLine(start, end, indent int) {
	switch {
	case p.current == "":
		p.fail(start, ReasonIndentation)
		return
	case !p.reading:
		return
	}
	if bad := p.controlByte(start, end); bad >= 0 {
		p.fail(bad, ReasonControlCharacter)
		return
	}
	content := start + indent
	line := p.text[content:end]
	switch {
	case !p.open:
		p.fail(content, ReasonMultilineValue)
	case line[0] == '\t':
		p.fail(content, ReasonIndentation)
	case isItemLine(line):
		p.indentedItem(content, end, indent)
	case p.itemIndent < 0 && looksLikeMapping(line):
		p.fail(content, ReasonNotAString)
	default:
		p.fail(content, ReasonMultilineValue)
	}
}

// indentedItem reads an item of a block list indented by indent spaces. Every item of one list shares its indent.
func (p *frontmatterParser) indentedItem(start, end, indent int) {
	if p.itemIndent >= 0 && indent != p.itemIndent {
		p.fail(start, ReasonIndentation)
		return
	}
	p.itemIndent = indent
	p.item(start, end)
}

// item reads the value after an item's dash, which must be a string.
func (p *frontmatterParser) item(dash, end int) {
	p.declare()
	start := skipSpacesAndTabs(p.text, dash+1, end)
	if start == end || p.text[start] == '#' {
		p.fail(dash, ReasonNotAString)
		return
	}
	null, problem := parseInlineValue(p.text, start, end, true, p.tick, p.emit)
	switch {
	case problem.found():
		p.fail(problem.offset, problem.reason)
	case null:
		p.fail(start, ReasonNotAString)
	}
}

// looksLikeMapping reports a line holding a colon followed by a space, a tab or the end of the line, as a mapping's
// key does.
func looksLikeMapping(line []byte) bool {
	return bytes.HasSuffix(line, []byte(":")) || bytes.Contains(line, []byte(": ")) || bytes.Contains(line, []byte(":\t"))
}
