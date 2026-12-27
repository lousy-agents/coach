package doctor

import "bytes"

// goesOnIndented reports whether line goes on, or may yet go on, the open paragraph of a list item though a blank line
// stands before it. Claude Code reads the lines of a list item one by one, and one indented by four columns or more that
// goes on a paragraph brings with it all the indented code it would start, blank lines and all.
func (b *markdownBlocks) goesOnIndented(line markdownLine) bool {
	if !b.asClaude || b.leaf != leafParagraph || !b.inListItem() {
		return false
	}
	if line.isBlank() {
		b.held = b.indented
		return b.held
	}
	held := b.held
	b.held = false
	if !held || line.indent() < tabStop {
		return false
	}
	b.goOnParagraph(line)
	return true
}

// insideAsClaude is insideOf to Claude Code: a line right below a list item's text is in that item whatever its
// indentation and whatever block it goes on, unless a blank line stands anywhere in the item, or the line starts a block.
func (b *markdownBlocks) insideAsClaude(line markdownLine) (markdownLine, int) {
	ended := b.itemEnded
	inside, whole := 0, true
	starts := onceForLine(startsNoText)
	for inside < len(b.containers) {
		container := &b.containers[inside]
		rest := line
		if !container.quote && !rest.wideTabs {
			rest.wideTabs = true
			rest.findInk()
		}
		if whole = container.continuesOn(&rest); whole {
			line = rest
		} else if ended || line.isBlank() || container.quote || container.blank || line.indent() < tabStop && starts(&line) {
			break
		}
		inside++
	}
	b.itemEnded = whole && line.indent() >= tabStop
	if line.isBlank() {
		for i := range b.containers {
			b.containers[i].blank = true
		}
	}
	return line, inside
}

// onceForLine returns read, which it calls again only once more of the line than its indentation has been taken.
func onceForLine(read func(*markdownLine) bool) func(*markdownLine) bool {
	ink, answer := -1, false
	return func(line *markdownLine) bool {
		if ink != line.ink {
			ink, answer = line.ink, read(line)
		}
		return answer
	}
}

// endsItem reports whether text in only the first inside containers ends a list item: to Claude Code, any that
// insideAsClaude leaves out of the item does, where CommonMark has it go on the item's paragraph.
func (b *markdownBlocks) endsItem(inside int) bool {
	return b.asClaude && inside < len(b.containers) && !b.containers[inside].quote
}

// startsNoText reports a line that starts a list item, a fence, a rule, HTML with a start tag or a comment, or with a #, which
// ends a list item though no space follows it.
func startsNoText(line *markdownLine) bool {
	text := line.rest()
	_, isFence := fenceOpening(text)
	isTag := len(text) > 1 && text[0] == '<' && isASCIILetter(text[1]) && bytes.IndexByte(text, '>') > 0
	return isFence || isTag || bytes.HasPrefix(text, []byte("#")) || line.isRule() || listMarkerLength(text) > 0 || bytes.HasPrefix(text, commentOpening)
}

// inItemText reports whether text right inside the innermost container is a list item's to Claude Code: not that after a list
// in the item.
func (b *markdownBlocks) inItemText() bool {
	return b.inListItem() && !b.containers[len(b.containers)-1].pastList
}

// isInItem reports whether a line in the first inside containers follows the text of a list item, whether it is in that
// item or ends it, and not that of a block quote.
func (b *markdownBlocks) isInItem(inside int) bool {
	return b.endsItem(inside) || inside == len(b.containers) && b.inItemText()
}

// startsHTML reports whether line may start HTML: to Claude Code it goes on a paragraph instead when it is indented and
// inside whatever the paragraph is in, unless that is a list item.
func (b *markdownBlocks) startsHTML(line *markdownLine, inside int) bool {
	return !b.asClaude || !b.goesOnParagraph(inside) || b.inItemText() || line.indent() == 0
}
