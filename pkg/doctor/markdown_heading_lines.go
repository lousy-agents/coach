package doctor

import "bytes"

// textAboveHTML is the open paragraph that an HTML block came right below. To Claude Code the two are one heading, imports and
// all, when an underline comes right below both and no line of them starts a block of its own.
type textAboveHTML struct {
	lines []proseLines
	kind  proseKind
}

// keepAboveHTML keeps the paragraph that is open above line, which starts an HTML block that a blank line ends, when the two
// may be one heading.
func (b *markdownBlocks) keepAboveHTML(line markdownLine, inside int) {
	if !b.html.untilBlank || !b.goesOnParagraph(inside) || b.startsOther || line.startsOther() {
		return
	}
	b.above.lines, b.above.kind = append(b.above.lines[:0], b.paragraph...), b.paragraphKind()
	b.leaf = leafNone
}

// endAboveHTML gives the paragraph above an HTML block to prose, as it is no heading.
func (b *markdownBlocks) endAboveHTML() {
	if len(b.above.lines) > 0 {
		b.prose(b.above.lines, b.above.kind)
		b.above.lines = b.above.lines[:0]
	}
}

// underlinesHTML reports a line that makes a heading of the open HTML block and the paragraph above it, and ends it.
func (b *markdownBlocks) underlinesHTML(line markdownLine) bool {
	if len(b.above.lines) == 0 {
		return false
	}
	if text := line.rest(); line.indent() < tabStop && isUnderline(text) && len(bytes.TrimRight(text, " ")) == runLength(text) {
		b.prose(append(b.above.lines, b.paragraph...), heading)
		b.above.lines, b.leaf = b.above.lines[:0], leafNone
		return true
	}
	if line.startsOther() {
		b.endAboveHTML()
	}
	return false
}

// startsOther reports a line that no heading of several lines goes on past, since to Claude Code it looks like the start of a
// list item, a heading, a fence, a quote, code or a tag alone.
func (l *markdownLine) startsOther() bool {
	text := l.rest()
	if len(text) == 0 || l.indent() >= tabStop {
		return true
	}
	switch text[0] {
	case '#', '>':
		return true
	case '`', '~':
		return runLength(text) >= 3
	case '<':
		return len(text) > 2 && bytes.IndexByte(text, '>') == len(text)-1
	}
	length := listMarkerLength(text)
	return length > 0 && length < len(text) && text[length] == ' ' && l.indent() == 0
}
