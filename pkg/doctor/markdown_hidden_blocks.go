package doctor

import "bytes"

// goesOn reports whether the open leaf, if it is one the scanner leaves out, takes the line.
func (b *markdownBlocks) goesOn(line *markdownLine) bool {
	switch b.leaf {
	case leafFence:
		if b.fence.closedBy(line) {
			b.leaf = leafNone
		}
		return true
	case leafVerbatimHTML:
		if closesVerbatimHTML(line.rest()) {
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

// readAfterComment reads what follows a comment on its line: nothing, another comment, or text. The text is a paragraph
// of its own, so a next line indented by four columns is code, as it is to CommonMark, which leaves the whole line as
// HTML (consensus panel round 19, Q3).
func (b *markdownBlocks) readAfterComment(line markdownLine) {
	for bytes.HasPrefix(line.rest(), commentOpening) {
		length := commentLength(line.rest())
		if length < 0 {
			b.leaf = leafComment
			return
		}
		line.takeTo(line.ink + length)
	}
	if !line.isBlank() {
		b.prose(withLine(nil, line))
	}
}
