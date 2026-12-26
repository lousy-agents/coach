package doctor

// markdownLeaf is what kind of block the scanner's last line left open inside its lists and block quotes.
type markdownLeaf int8

const (
	leafNone markdownLeaf = iota
	leafParagraph
	leafFence
	leafIndentedCode
	leafVerbatimHTML
	leafHTML
	leafComment
)

// markdownBlocks finds the text of a file in which a link or an import can be, line by line, by CommonMark 0.31's block
// structure (docs/doctor/spec.md, "References" and "Imports"; consensus panel rounds 18, Q1, and 22, Q1). It leaves out
// fenced and indented code, <pre>-type HTML blocks and HTML comments that start a line, and gives each paragraph and
// heading to prose. A block it leaves out ends with the list item or block quote it is in. With asClaude it reads as
// Claude Code does (docs/doctor/claude-code-imports.md): it leaves out every other HTML block too, and follows it where
// it departs from CommonMark.
type markdownBlocks struct {
	text []byte
	// from is where the first line to read starts.
	from int
	// body is where the text's frontmatter ends, 0 when it has none. No block goes on past it.
	body       int
	containers []markdownContainer
	leaf       markdownLeaf
	fence      markdownFence
	asClaude   bool
	html       htmlBlock
	// indented marks an open paragraph in a list item whose last line Claude Code reads as indented code that goes on it,
	// and held one that a blank line after such a line has not ended yet.
	indented, held bool
	// underlined marks the open paragraph as the heading that the line being read makes it.
	underlined bool
	// itemEnded is set by a line that no text without a list item's indentation can follow in that item, to Claude Code:
	// a blank one, a heading, a rule, one that starts with a fence, or one indented by four columns more than the item.
	itemEnded bool
	// paragraph holds the open paragraph's lines, and prose takes those of each paragraph and heading, which it must not
	// keep.
	paragraph []proseLines
	prose     func([]proseLines, proseKind)
	// definition is how far the open paragraph has come as a link definition, to Claude Code.
	definition definitionLines
	// charge is scan's.
	charge func(int) bool
}

// scan reads every line of the text, and stops when charge, which it calls with the bytes it reads, returns false.
func (b *markdownBlocks) scan(charge func(int) bool) {
	b.charge = charge
	for start := b.from; start < len(b.text); {
		if start == b.body {
			b.endBlocks(0)
		}
		line := lineAt(b.text, start)
		b.read(newMarkdownLine(b.text, line))
		if !charge(line.next - start + len(b.containers)) {
			return
		}
		start = line.next
	}
	b.endBlocks(0)
}

func (b *markdownBlocks) read(line markdownLine) {
	line, inside := b.insideOf(line)
	if inside == len(b.containers) && (b.goesOn(&line) || b.goesOnIndented(line)) {
		return
	}
	if b.goesOnParagraph(inside) && b.definition.endsBefore(line) {
		b.endBlocks(inside)
	}
	for b.opensContainer(&line, inside) {
		inside = len(b.containers)
	}
	switch {
	case inside > maxMarkdownContainers:
		// The line is nested too deep to read, so it is code, and nothing it holds opens a block.
	case line.isBlank():
		b.itemEnded = true
		b.endBlocks(inside)
	case b.opensLeaf(&line, inside):
	case b.leaf == leafParagraph && !b.endsItem(inside):
		// A line with no marker still continues the paragraph of the list item or block quote above it.
		b.indented = line.indent() >= tabStop && inside == len(b.containers)
		b.goOnParagraph(line)
	default:
		b.endBlocks(inside)
		b.startParagraph(line)
	}
}

// insideOf returns line without what the open containers it goes on in need, and how many they are.
func (b *markdownBlocks) insideOf(line markdownLine) (markdownLine, int) {
	if b.asClaude {
		return b.insideAsClaude(line)
	}
	inside := 0
	for inside < len(b.containers) && b.containers[inside].continuesOn(&line) {
		inside++
	}
	return line, inside
}

// endBlocks ends the open leaf, and every list item and block quote past the first inside ones.
func (b *markdownBlocks) endBlocks(inside int) {
	if b.leaf == leafParagraph {
		b.prose(b.paragraph, b.paragraphKind())
	}
	b.leaf, b.held, b.underlined, b.containers = leafNone, false, false, b.containers[:inside]
}

// inListItem reports whether the innermost open list item or block quote is a list item.
func (b *markdownBlocks) inListItem() bool {
	last := len(b.containers) - 1
	return last >= 0 && !b.containers[last].quote
}
