package noshow

func (b *markdownBlocks) startParagraph(line markdownLine) {
	b.leaf, b.indented, b.startsOther, b.paragraph = leafParagraph, false, false, b.paragraph[:0]
	b.definition = definitionLines{state: beforeLabel}
	b.goOnParagraph(line)
}

func (b *markdownBlocks) goOnParagraph(line markdownLine) {
	b.paragraph = withLine(b.paragraph, line)
	if b.asClaude {
		b.startsOther = b.startsOther || line.startsOther()
		b.definition.add(line.definitionText(), func() []byte {
			text := definitionText(b.text, b.paragraph)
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
	// htmlText is an HTML block that a blank line ends, in which Claude Code reads no import.
	htmlText
)

func (b *markdownBlocks) paragraphKind() proseKind {
	if b.inItemText() && !b.underlined {
		return itemParagraph
	}
	return plainParagraph
}
