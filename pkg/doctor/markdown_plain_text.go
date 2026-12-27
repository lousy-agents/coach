package doctor

import (
	"cmp"
	"slices"
)

// plainText is where a Markdown file holds text that is no code and no comment: in lines, but not in skips. Both are in
// order.
type plainText struct {
	lines, skips []byteRange
}

// findPlainText reads text from the byte body on by the blocks that references are found by (docs/doctor/spec.md,
// "References"), so HTML other than <pre> and its like is text.
func findPlainText(text []byte, body int, charge func(int) bool) plainText {
	found := plainText{}
	blocks := markdownBlocks{text: text, body: body, prose: func(lines []proseLines, _ proseKind) {
		for _, line := range lines {
			found.lines = append(found.lines, byteRange{line.start, line.end})
		}
		prose := newMarkdownProse(text, lines, "\n")
		for _, skip := range codeAndComments(prose.text, charge) {
			found.skips = append(found.skips, byteRange{prose.inFile(skip.start), prose.inFile(skip.end-1) + 1})
		}
	}}
	blocks.scan(charge)
	return found
}

// codeAndComments returns the code spans and comments in text, a paragraph's.
func codeAndComments(text []byte, charge func(int) bool) []byteRange {
	scan := linkScan{text: text, charge: charge, spans: codeSpans{text: text, charge: charge}, commentsEnd: true}
	found := []byteRange{}
	for at := 0; at < len(text) && charge(1); {
		next := at + 1
		switch text[at] {
		case '\\':
			next = scan.step(at)
		case '`', '<':
			if next = scan.step(at); next > at+1 {
				found = append(found, byteRange{at, next})
			}
		}
		if !charge(next - at - 1) {
			break
		}
		at = next
	}
	return found
}

func (p plainText) holds(at int) bool {
	_, isLine := rangeAt(p.lines, at)
	_, isSkip := rangeAt(p.skips, at)
	return isLine && !isSkip
}

func rangeAt(ranges []byteRange, at int) (byteRange, bool) {
	next, _ := slices.BinarySearchFunc(ranges, at, func(each byteRange, at int) int { return cmp.Compare(each.end, at+1) })
	if next == len(ranges) || ranges[next].start > at {
		return byteRange{}, false
	}
	return ranges[next], true
}
