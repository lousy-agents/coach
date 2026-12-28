package noshow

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
// structure (docs/noshow/spec.md, "References" and "Imports"; consensus panel rounds 18, Q1, and 22, Q1). It leaves out
// fenced and indented code, <pre>-type HTML blocks and HTML comments that start a line, and gives each paragraph and
// heading to prose. A block it leaves out ends with the list item or block quote it is in. With asClaude it reads as
// Claude Code does (docs/noshow/claude-code-imports.md): every other HTML block is no paragraph either, so it gives one that
// a blank line ends as htmlText and leaves out the rest, and it follows Claude Code where that departs from CommonMark.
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
	// paragraph holds the lines of the open paragraph, or of the open HTML block that a blank line ends, and prose takes those
	// of each such block and each heading, which it must not keep.
	paragraph []proseLines
	prose     func([]proseLines, proseKind)
	above     textAboveHTML
	// startsOther marks an open paragraph with a line in it that no heading goes on past.
	startsOther bool
	// definition is how far the open paragraph has come as a link definition, to Claude Code.
	definition definitionLines
	// lineStart is where the line being read starts, or the end of the text once all are read.
	lineStart int
	// readTo is where the last line that was read ahead of the scan ends.
	readTo int
	// charge is scan's.
	charge func(int) bool
}

// scan reads every line of the text, and stops when charge, which it calls with the bytes it reads, returns false.
func (b *markdownBlocks) scan(charge func(int) bool) {
	b.charge = charge
	for b.lineStart = b.from; b.lineStart < len(b.text); {
		if b.lineStart == b.body {
			b.endBlocks(0)
		}
		line := lineAt(b.text, b.lineStart)
		b.read(b.lineOf(line))
		if !charge(line.next - line.start + len(b.containers)) {
			return
		}
		b.lineStart = max(line.next, b.readTo)
	}
	b.endBlocks(0)
}

func (b *markdownBlocks) lineOf(line textLine) markdownLine {
	l := newMarkdownLine(b.text, line)
	l.asClaude = b.asClaude
	return l
}

func (b *markdownBlocks) read(line markdownLine) {
	line, inside := b.insideOf(line)
	if inside == len(b.containers) && (b.goesOn(&line) || b.goesOnIndented(line)) {
		return
	}
	if b.goesOnParagraph(inside) && b.goesOnDefinition(line, inside) {
		return
	}
	for b.opensContainer(&line, inside) {
		inside = len(b.containers)
	}
	switch {
	case b.goesOnPastTab(line, inside):
		b.goOnParagraph(line)
	case inside > maxMarkdownContainers:
		// The line is nested too deep to read, so it is code, and nothing it holds opens a block.
	case line.isBlank():
		b.itemEnded = inside == 0 || !b.containers[inside-1].quote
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
	switch {
	case b.leaf == leafParagraph:
		b.trimLastOfList(inside)
		b.prose(b.paragraph, b.paragraphKind())
	case b.leaf == leafHTML && b.html.untilBlank:
		b.endAboveHTML()
		b.prose(b.paragraph, htmlText)
	}
	if inside > 0 && inside < len(b.containers) && !b.containers[inside].quote {
		b.containers[inside-1].pastList = true
	}
	b.leaf, b.held, b.underlined, b.containers = leafNone, false, false, b.containers[:inside]
}

// inListItem reports whether the innermost open list item or block quote is a list item.
func (b *markdownBlocks) inListItem() bool {
	last := len(b.containers) - 1
	return last >= 0 && !b.containers[last].quote
}
