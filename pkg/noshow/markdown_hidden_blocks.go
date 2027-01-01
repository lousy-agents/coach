package noshow

import "bytes"

// goesOn reports whether the open leaf, if it is one the scanner leaves out, takes the line.
func (b *markdownBlocks) goesOn(line *markdownLine) bool {
	switch b.leaf {
	case leafFence:
		if b.fence.closedBy(line) {
			b.leaf, b.itemEnded = leafNone, true
		}
		return true
	case leafVerbatimHTML:
		if b.closesVerbatim(line.rest()) {
			b.leaf = leafNone
		}
		return true
	case leafHTML:
		if b.html.untilBlank {
			return b.goesOnHTML(*line)
		}
		if b.html.endsOn(line.rest()) {
			b.leaf = leafNone
		}
		return true
	case leafIndentedCode:
		return line.indent() >= tabStop
	case leafComment:
		if end := bytes.Index(line.rest(), commentClosing); end >= 0 {
			line.takeTo(line.ink + end + len(commentClosing))
			b.leaf = leafNone
			b.readAfterComment(*line)
		}
		return true
	}
	return false
}

// readAfterComment reads a line from a comment that starts it or that ended on it: another comment, or text. The text is a paragraph
// of its own, so a next line indented by four columns is code, as it is to CommonMark, which leaves the whole line as
// HTML (consensus panel round 19, Q3).
func (b *markdownBlocks) readAfterComment(line markdownLine) {
	if b.asClaude {
		b.readBetweenComments(line)
		return
	}
	for bytes.HasPrefix(line.rest(), commentOpening) {
		length := commentLength(line.rest())
		if length < 0 {
			b.leaf = leafComment
			return
		}
		line.takeTo(line.ink + length)
	}
	if !line.isBlank() {
		b.prose(withLine(nil, line), afterComment)
	}
}
