package doctor

func (b *markdownBlocks) startParagraph(line markdownLine) {
	b.leaf, b.indented, b.paragraph = leafParagraph, false, b.paragraph[:0]
	b.definition = definitionLines{state: beforeLabel}
	b.goOnParagraph(line)
}

func (b *markdownBlocks) goOnParagraph(line markdownLine) {
	b.paragraph = withLine(b.paragraph, line)
	if b.asClaude {
		b.definition.add(line.rest(), func() []byte {
			text := newMarkdownProse(b.text, b.paragraph, "\n").text
			b.charge(len(text))
			return text
		})
	}
}

// proseKind says which text prose is given.
type proseKind int8

const (
	plainParagraph proseKind = iota
	// itemParagraph is a paragraph right inside a list item, and afterComment the rest of a line that starts with an HTML
	// comment, given as the parts of it between comments: Claude Code reads the whole text of either for imports, code
	// spans included.
	itemParagraph
	afterComment
	heading
)

func (b *markdownBlocks) paragraphKind() proseKind {
	if b.inListItem() && !b.underlined {
		return itemParagraph
	}
	return plainParagraph
}
