package doctor

// markdownLeaf is what kind of block the scanner's last line left open inside its lists and block quotes.
type markdownLeaf int8

const (
	leafNone markdownLeaf = iota
	leafParagraph
	leafFence
	leafIndentedCode
	leafVerbatimHTML
	leafComment
)

// markdownBlocks finds the text of a file in which a link can be, line by line, by CommonMark 0.31's block structure
// (docs/doctor/spec.md, "References"; consensus panel round 18, Q1). It leaves out fenced and indented code, <pre>-type
// HTML blocks and HTML comments that start a line, and gives each paragraph and heading to prose. A block it leaves
// out ends with the list item or block quote it is in.
type markdownBlocks struct {
	text []byte
	// body is where the text's frontmatter ends, 0 when it has none. No block goes on past it.
	body       int
	containers []markdownContainer
	leaf       markdownLeaf
	fence      markdownFence
	// paragraph holds the open paragraph's lines, and prose takes those of each paragraph and heading.
	paragraph []proseLines
	prose     func([]proseLines)
}

// scan reads every line of the text, and stops when charge, which it calls with the bytes it reads, returns false.
func (b *markdownBlocks) scan(charge func(int) bool) {
	for start := 0; start < len(b.text); {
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
	inside := 0
	for inside < len(b.containers) && b.containers[inside].continuesOn(&line) {
		inside++
	}
	if inside == len(b.containers) && b.goesOn(&line) {
		return
	}
	for b.opensContainer(&line, inside) {
		inside = len(b.containers)
	}
	switch {
	case inside > maxMarkdownContainers:
		// The line is nested too deep to read, so it is code, and nothing it holds opens a block.
	case line.isBlank():
		b.endBlocks(inside)
	case b.opensLeaf(&line, inside):
	case b.leaf == leafParagraph:
		// A line with no marker still continues the paragraph of the list item or block quote above it.
		b.paragraph = withLine(b.paragraph, line)
	default:
		b.endBlocks(inside)
		b.startParagraph(line)
	}
}

func (b *markdownBlocks) startParagraph(line markdownLine) {
	b.leaf, b.paragraph = leafParagraph, withLine(b.paragraph[:0], line)
}

// endBlocks ends the open leaf, and every list item and block quote past the first inside ones.
func (b *markdownBlocks) endBlocks(inside int) {
	if b.leaf == leafParagraph {
		b.prose(b.paragraph)
	}
	b.leaf, b.containers = leafNone, b.containers[:inside]
}
