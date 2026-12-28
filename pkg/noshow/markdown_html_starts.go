package noshow

import "bytes"

// opensHTML opens the HTML block the line starts below the first inside containers, one of verbatimTags, a comment or,
// for Claude Code, any other, and reports whether there is one.
func (b *markdownBlocks) opensHTML(line *markdownLine, inside int) bool {
	text := line.rest()
	switch {
	case opensVerbatimHTML(text):
		b.endBlocks(inside)
		b.html = htmlBlock{closing: verbatimClosing(text)}
		if !b.closesVerbatim(text) {
			b.leaf = leafVerbatimHTML
		}
	case bytes.HasPrefix(text, commentOpening):
		b.endBlocks(inside)
		if b.asClaude && commentLength(text) < 0 {
			b.leaf = leafComment
			break
		}
		b.readAfterComment(*line)
	case b.opensOtherHTML(text, inside):
		b.keepAboveHTML(*line, inside)
		b.endBlocks(inside)
		if !b.html.endsOn(text) {
			b.leaf, b.paragraph = leafHTML, withLine(b.paragraph[:0], *line)
		}
	default:
		return false
	}
	return true
}
