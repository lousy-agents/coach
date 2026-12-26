package doctor

// takeListMarkerAsClaude is takeListMarker by Claude Code's reading of what stands between the marker and the text: only
// the spaces before a tab count towards how far the item's lines are indented, and a tab right after the marker is three
// columns wide. wide reports four columns or more there, and then a line with less than the item's indentation ends it.
func (l *markdownLine) takeListMarkerAsClaude(interrupts bool) (item markdownContainer, wide, found bool) {
	content, length := *l, listMarkerLength(l.rest())
	item, found = l.takeListMarker(interrupts)
	if !found {
		return item, false, false
	}
	item.indent, item.blank = content.indent()+length, item.empty
	content.takeMarker(length)
	spaces := content.spaces()
	switch {
	case item.empty:
		spaces = 1
	case spaces > tabStop:
		wide, spaces = true, 1
	}
	content.takeIndent(spaces)
	if !content.wideTabs {
		content.column = 0
		if spaces == 0 {
			content.column = 1
		}
		content.findInk()
	}
	*l, item.indent = content, item.indent+spaces
	return item, wide || spaces == tabStop || spaces == 0 && content.indent() >= tabStop, true
}

// spaces returns how many spaces come next, up to a tab. With wideTabs, a tab is four of them.
func (l *markdownLine) spaces() int {
	if l.wideTabs {
		return l.indent()
	}
	count := 0
	for l.at+count < l.ink && l.text[l.at+count] == ' ' {
		count++
	}
	return count
}

// startsItemAsClaude reports whether the list marker the line starts with starts an item to Claude Code, below the first
// inside containers. One with a tab after it goes on a paragraph outside a list, and one with a single space or tab and
// nothing else is text, unless it goes on a list.
func (b *markdownBlocks) startsItemAsClaude(line *markdownLine, inside int) bool {
	text := line.rest()
	length := listMarkerLength(text)
	if length == 0 || length == len(text) {
		return length > 0
	}
	isTab := text[length] == '\t' && !line.wideTabs
	if isTab && b.goesOnParagraph(inside) {
		return false
	}
	goesOnList := inside < len(b.containers) && b.containers[inside].mark == text[length-1]
	return goesOnList || length+1 < len(text) || !isTab && text[length] == '\t'
}
