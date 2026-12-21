package doctor

// keyValue reads the value a key the library reads gives after its colon, from after to the end of its line. No value
// leaves the key open for a block list.
func (p *frontmatterParser) keyValue(after, end int) {
	if bad := p.controlByte(after, end); bad >= 0 {
		p.fail(bad, ReasonControlCharacter)
		return
	}
	start := skipSpacesAndTabs(p.text, after, end)
	if start == end || p.text[start] == '#' {
		p.open = true
		return
	}
	null, problem := parseInlineValue(p.text, start, end, false, p.tick, p.emit)
	switch {
	case problem.found():
		p.fail(problem.offset, problem.reason)
	case !null:
		p.declare()
	}
}
