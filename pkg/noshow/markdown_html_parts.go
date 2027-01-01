package noshow

import "bytes"

// htmlParts goes through the parts of an HTML block's text that are neither a comment nor code: neither in a fence nor in an
// element of codeTags. What nothing closes goes on to the end of the block.
type htmlParts struct {
	text   []byte
	charge func(int) bool
	// start and end are the part that next found, at is where the look for the one after it starts, and lineEnd
	// where the line that holds at ends.
	start, end, at, lineEnd int
}

// next moves to the next part, and returns false when there is none.
func (p *htmlParts) next() bool {
	if p.at >= len(p.text) {
		return false
	}
	p.start = p.at
	p.end, p.at = p.nextHidden(p.at)
	return p.charge(p.at - p.start)
}

// nextHidden returns where the first comment or code from from on starts and ends, or the end of the text twice.
func (p *htmlParts) nextHidden(from int) (start, end int) {
	for at := from; at < len(p.text); at = p.lineEnd + 1 {
		if start, end, found := p.hiddenInLine(at); found {
			return start, end
		}
	}
	return len(p.text), len(p.text)
}

// hiddenInLine returns where the first comment or code that starts in the rest of a line, which starts at at, starts and ends.
func (p *htmlParts) hiddenInLine(at int) (start, end int, found bool) {
	if at == 0 || p.text[at-1] == '\n' {
		p.lineEnd = endOfLine(p.text, at)
		if fence, opens := fenceOpening(p.text[at:p.lineEnd]); opens {
			return at, p.endOfFence(fence), true
		}
	}
	for ; at < p.lineEnd; at++ {
		next := bytes.IndexByte(p.text[at:p.lineEnd], '<')
		if next < 0 {
			break
		}
		at += next
		if length := hiddenHTMLLength(p.text[at:]); length > 0 {
			p.goOnTo(at + length)
			return at, at + length, true
		}
	}
	return 0, 0, false
}

// goOnTo sets lineEnd for the line that holds at, which is not above the line it is set for.
func (p *htmlParts) goOnTo(at int) {
	if at > p.lineEnd {
		p.lineEnd = endOfLine(p.text, at)
	}
}

// endOfFence returns where the fence that the line up to lineEnd opens ends.
func (p *htmlParts) endOfFence(fence markdownFence) int {
	for p.lineEnd < len(p.text) {
		at := p.lineEnd + 1
		p.lineEnd = endOfLine(p.text, at)
		line := p.text[at:p.lineEnd]
		if length := runLength(line); length >= fence.length && line[0] == fence.char && isBlankText(line[length:]) {
			break
		}
	}
	return p.lineEnd
}
