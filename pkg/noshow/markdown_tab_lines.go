package noshow

import (
	"bytes"
	"slices"
)

// goesOnPastTab reports a blank line with a tab in it that goes on a paragraph, which to Claude Code only a line that is
// empty or holds spaces alone ends, unless the paragraph is in a list. A tab right after a quote's mark is part of the mark.
func (b *markdownBlocks) goesOnPastTab(line markdownLine, inside int) bool {
	if !b.asClaude || !line.isBlank() || !b.goesOnParagraph(inside) {
		return false
	}
	space := line.text[line.at:line.end]
	if inside > 0 && line.text[line.at-1] == '>' {
		space = bytes.TrimPrefix(space, []byte("\t"))
	}
	return bytes.IndexByte(space, '\t') >= 0 && !slices.ContainsFunc(b.containers, func(c markdownContainer) bool { return !c.quote })
}
