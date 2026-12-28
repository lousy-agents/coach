package noshow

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
	if line.isRule() {
		return false
	}
	item, found := b.takeListMarker(line, inside)
	if !found {
		return false
	}
	b.endBlocks(inside)
	b.containers = append(b.containers, item)
	return true
}

func (b *markdownBlocks) takeListMarker(line *markdownLine, inside int) (markdownContainer, bool) {
	interrupts := b.goesOnParagraph(inside)
	if !b.asClaude {
		return line.takeListMarker(interrupts)
	}
	if !b.startsItemAsClaude(line, inside) {
		return markdownContainer{}, false
	}
	item, wide, found := line.takeListMarkerAsClaude(interrupts)
	if found {
		b.itemEnded = wide
	}
	return item, found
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
		if b.leaf == leafParagraph && !b.endsItem(inside) {
			return false
		}
		b.endBlocks(inside)
		b.leaf = leafIndentedCode
	case isHeadingLine(text):
		b.endBlocks(inside)
		b.prose(withLine(nil, *line), heading)
		b.itemEnded = true
	case isFence:
		b.endBlocks(inside)
		b.leaf, b.fence, b.itemEnded = leafFence, fence, true
	case b.startsHTML(line, inside) && b.opensHTML(line, inside):
	case b.goesOnParagraph(inside) && !b.startsOther && isUnderline(text):
		b.underlined = true
		b.endBlocks(inside)
	case line.isRule():
		b.endBlocks(inside)
		b.itemEnded = true
	default:
		return false
	}
	return true
}
