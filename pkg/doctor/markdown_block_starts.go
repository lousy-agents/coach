package doctor

import "bytes"

// opensContainer takes the marker of a block quote or a list item off the line and opens it below the first inside
// containers, and reports whether there was one. A line indented by four columns or more holds none, nor does one that
// is already nested deeper than maxMarkdownContainers.
func (b *markdownBlocks) opensContainer(line *markdownLine, inside int) bool {
	if line.isBlank() || line.indent() >= tabStop || inside > maxMarkdownContainers {
		return false
	}
	if line.takeQuoteMark() {
		b.endBlocks(inside)
		b.containers = append(b.containers, markdownContainer{quote: true})
		return true
	}
	if isRuleLine(line.rest()) {
		return false
	}
	item, found := line.takeListMarker(b.goesOnParagraph(inside))
	if !found {
		return false
	}
	b.endBlocks(inside)
	b.containers = append(b.containers, item)
	return true
}

// goesOnParagraph reports whether a line inside the first inside containers is right below an open paragraph's.
func (b *markdownBlocks) goesOnParagraph(inside int) bool {
	return b.leaf == leafParagraph && inside == len(b.containers)
}

// opensLeaf opens the block the line starts below the first inside containers, or ends the paragraph it underlines,
// and reports whether it does either.
func (b *markdownBlocks) opensLeaf(line *markdownLine, inside int) bool {
	text := line.rest()
	fence, isFence := fenceOpening(text)
	switch {
	case line.indent() >= tabStop:
		if b.leaf == leafParagraph {
			return false
		}
		b.endBlocks(inside)
		b.leaf = leafIndentedCode
	case isHeadingLine(text):
		b.endBlocks(inside)
		b.prose(withLine(nil, *line))
	case isFence:
		b.endBlocks(inside)
		b.leaf, b.fence = leafFence, fence
	case opensVerbatimHTML(text):
		b.endBlocks(inside)
		if !closesVerbatimHTML(text) {
			b.leaf = leafVerbatimHTML
		}
	case bytes.HasPrefix(text, commentOpening):
		b.endBlocks(inside)
		b.readAfterComment(*line)
	case isRuleLine(text), b.goesOnParagraph(inside) && isUnderline(text):
		b.endBlocks(inside)
	default:
		return false
	}
	return true
}
