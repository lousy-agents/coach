package doctor

import "bytes"

// maxMarkdownContainers is how deep lists and block quotes nest before the scanner reads what is in them as code: far
// deeper than anyone writes, and it bounds what each line costs (consensus panel round 19, Q4).
const maxMarkdownContainers = 32

// markdownContainer is an open block quote or list item.
type markdownContainer struct {
	quote bool
	// indent is how many columns a list item's lines are indented by.
	indent int
	// empty marks a list item whose marker had nothing after it and that has no text yet: a blank line ends it.
	empty bool
	// blank marks a list item with a blank line in it.
	blank bool
	// mark is what a list item's marker ends in, which is the same for all the items of a list.
	mark byte
}

// continuesOn takes what the container needs off the line and reports whether the line goes on inside it.
func (c *markdownContainer) continuesOn(line *markdownLine) bool {
	switch {
	case c.quote:
		return line.takeQuoteMark()
	case line.isBlank():
		return !c.empty
	case line.indent() < c.indent:
		return false
	}
	c.empty = false
	line.takeIndent(c.indent)
	return true
}

// takeQuoteMark takes a block quote's mark, a > after at most three spaces with one space after it, and reports whether
// there is one.
func (l *markdownLine) takeQuoteMark() bool {
	if l.indent() >= tabStop || l.isBlank() || l.text[l.ink] != '>' {
		return false
	}
	l.takeMarker(1)
	l.takeIndent(1)
	return true
}

// takeListMarker takes a list item's marker and returns the item, and reports whether there is one. An item that
// interrupts a paragraph must hold text on its line, and start at 1 when it is numbered. After the marker come one to
// four spaces; with five or more, the item holds an indented block that starts one space after the marker.
func (l *markdownLine) takeListMarker(interrupts bool) (markdownContainer, bool) {
	length := listMarkerLength(l.rest())
	if length == 0 {
		return markdownContainer{}, false
	}
	after := *l
	after.takeMarker(length)
	item := markdownContainer{indent: l.indent() + length + 1, empty: after.isBlank(), mark: l.rest()[length-1]}
	if interrupts && (item.empty || length > 1 && string(l.rest()[:length-1]) != "1") {
		return markdownContainer{}, false
	}
	if spaces := after.indent(); !item.empty {
		if spaces > tabStop {
			spaces = 1
		}
		item.indent = l.indent() + length + spaces
		after.takeIndent(spaces)
	}
	*l = after
	return item, true
}

// maxListNumberDigits is how many digits CommonMark lets a numbered item's marker have.
const maxListNumberDigits = 9

// listMarkerLength returns the length of the list marker text starts with, or 0: -, + or *, or a number and . or ),
// then a space, a tab or the end of the line.
func listMarkerLength(text []byte) int {
	digits := 0
	for digits < len(text) && digits <= maxListNumberDigits && isDigit(text[digits]) {
		digits++
	}
	marks := []byte("-+*")
	if digits > 0 {
		marks = []byte(".)")
	}
	if digits > maxListNumberDigits || digits == len(text) || bytes.IndexByte(marks, text[digits]) < 0 {
		return 0
	}
	if digits+1 < len(text) && !isSpaceOrTab(text[digits+1]) {
		return 0
	}
	return digits + 1
}
