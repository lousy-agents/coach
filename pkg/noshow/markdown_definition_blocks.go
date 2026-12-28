package noshow

// goesOnDefinition reads line when it is part of the link definition that the open paragraph has been so far. It ends the
// paragraph above line when that is a whole definition.
func (b *markdownBlocks) goesOnDefinition(line markdownLine, inside int) bool {
	switch {
	case b.definition.takes(line):
		b.goOnParagraph(line)
		return true
	case line.isBlank() && b.takesTitleBelow(line):
		return true
	case b.definition.endsBefore(line):
		b.endBlocks(inside)
	}
	return false
}

// takesTitleBelow reads to the end of the title that is open above the blank line, when it ends below: to Claude Code a title
// in double quotes or parentheses may hold blank lines, as long as all of it is in the list items and quotes that are open.
func (b *markdownBlocks) takesTitleBelow(line markdownLine) bool {
	if b.definition.state != inTitle || b.definition.closing == '\'' {
		return false
	}
	length, closed := titleLength(b.text[line.at:], b.definition.closing)
	b.charge(length)
	next := -1
	if closed {
		next = b.lineAfterTitle(line, line.at+length)
	}
	if next < 0 || !b.areInside(line.at, line.at+length) {
		b.definition = definitionLines{}
		return false
	}
	b.paragraph = append(b.paragraph, proseLines{start: line.at, end: line.at + length})
	b.readTo, b.definition = next, definitionLines{state: wholeDefinition}
	return true
}

// lineAfterTitle returns where the line starts below the one that a title ends on at at, or -1 when more follows the title.
func (b *markdownBlocks) lineAfterTitle(blank markdownLine, at int) int {
	line := lineAt(b.text, at)
	after := b.text[at:line.end]
	if blank.wideTabs {
		after = withSpacesForTabs(after)
	}
	if afterSpaces(after, 0) == len(after) || blankLength(after) == len(after) && holdsList(b.containers) && b.listEndsAt(line.next) {
		return line.next
	}
	return -1
}

// areInside reports whether all the lines from start to end are in every open list item and block quote.
func (b *markdownBlocks) areInside(start, end int) bool {
	if len(b.containers) == 0 {
		return true
	}
	for start = lineAt(b.text, start).next; start < end; {
		line := lineAt(b.text, start)
		b.charge(len(b.containers))
		if _, goOn := goingOn(b.containers, b.lineOf(line)); goOn < len(b.containers) {
			return false
		}
		start = line.next
	}
	return true
}
