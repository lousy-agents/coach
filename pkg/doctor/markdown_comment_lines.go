package doctor

import "bytes"

// readBetweenComments gives prose the parts of line between its comments, as one text: to Claude Code, a line that a
// comment starts, or that one ends on, is HTML with the comments taken out. A comment that does not end on the line is
// text to it.
func (b *markdownBlocks) readBetweenComments(line markdownLine) {
	between := []proseLines{}
	for at := line.ink; at < line.end; {
		opening := bytes.Index(line.text[at:line.end], commentOpening)
		length := -1
		if opening >= 0 {
			length = commentLength(line.text[at+opening : line.end])
		}
		if length < 0 {
			between = append(between, proseLines{start: at, end: line.end})
			break
		}
		if opening > 0 {
			between = append(between, proseLines{start: at, end: at + opening})
		}
		at += opening + length
	}
	if len(between) > 0 {
		b.prose(between, afterComment)
	}
}
