package doctor

// markdownLine reads one line of Markdown by column, where a tab moves to the next multiple of 4, so what a list item
// or a block quote needs of a line's indentation is taken off it and the rest is read as a line of its own.
type markdownLine struct {
	text []byte
	// at is the next byte to read and column its column, which lies inside a tab that was taken in part. end is where
	// the line ends, its line end left out.
	at, column, end int
	// ink is the first byte from at on that is no space or tab, or end, and inkColumn its column.
	ink, inkColumn int
	// wideTabs makes each tab four columns wide wherever it stands, as Claude Code reads the lines of a list item below
	// its first.
	wideTabs bool
	// noRuleBefore is where the line first holds something no thematic break that starts before it can.
	noRuleBefore int
	// asClaude has the line read as Claude Code does, which reads what follows a block quote's mark as a line of its own.
	asClaude bool
}

const tabStop = 4

func newMarkdownLine(text []byte, line textLine) markdownLine {
	l := markdownLine{text: text, at: line.start, end: line.end}
	l.findInk()
	return l
}

func (l *markdownLine) findInk() {
	l.ink, l.inkColumn = l.at, l.column
	for l.ink < l.end && isSpaceOrTab(l.text[l.ink]) {
		l.inkColumn += l.columnsOf(l.text[l.ink], l.inkColumn)
		l.ink++
	}
}

// columnsOf returns how many columns the space or tab c takes at column.
func (l *markdownLine) columnsOf(c byte, column int) int {
	switch {
	case c != '\t':
		return 1
	case l.wideTabs:
		return tabStop
	}
	return tabStop - column%tabStop
}

func (l *markdownLine) indent() int { return l.inkColumn - l.column }

func (l *markdownLine) isBlank() bool { return l.ink == l.end }

// rest is the line from its first byte that is no space or tab.
func (l *markdownLine) rest() []byte { return l.text[l.ink:l.end] }

// definitionText is rest as Claude Code reads a link definition in it.
func (l *markdownLine) definitionText() []byte {
	return proseLines{start: l.ink, end: l.end, tabsAreSpaces: l.wideTabs}.definitionText(l.text)
}

// takeIndent takes columns off the line's indentation, or all of it when it is less.
func (l *markdownLine) takeIndent(columns int) {
	for columns > 0 && l.at < l.ink {
		width := l.columnsOf(l.text[l.at], l.column)
		if width > columns {
			l.column += columns
			return
		}
		l.column += width
		columns -= width
		l.at++
	}
}

// takeMarker takes the line's indentation and the length bytes after it, such as a list item's marker.
func (l *markdownLine) takeMarker(length int) {
	l.at, l.column = l.ink+length, l.inkColumn+length
	l.findInk()
}

// takeTo takes the line up to at, which lies past its indentation.
func (l *markdownLine) takeTo(at int) { l.takeMarker(at - l.ink) }
