package doctor

import "bytes"

// lineCursor places offsets in text that come in increasing order, so placing them all reads each byte once.
type lineCursor struct {
	text      []byte
	line      int
	lineStart int
	countedTo int
}

func newLineCursor(text []byte) lineCursor { return lineCursor{text: text, line: 1} }

// positionOf returns the 1-based line and byte column of offset, counting the lines from where the last call left off.
func (c *lineCursor) positionOf(offset int) (int, int) {
	for {
		lf := bytes.IndexByte(c.text[c.countedTo:offset], '\n')
		if lf < 0 {
			break
		}
		c.line++
		c.lineStart = c.countedTo + lf + 1
		c.countedTo = c.lineStart
	}
	c.countedTo = offset
	return c.line, offset - c.lineStart + 1
}

// rangeOf returns the range of text[start:end], which must come after every offset placed before.
func (c *lineCursor) rangeOf(start, end int) Range {
	line, column := c.positionOf(start)
	endLine, endColumn := c.positionOf(end)
	return Range{StartLine: line, EndLine: endLine, StartColumn: column, EndColumn: endColumn}
}
