package doctor

import "bytes"

// withoutBOM returns raw without one leading UTF-8 BOM. Positions are counted in what it returns, so a BOM shifts no
// column.
func withoutBOM(raw []byte) []byte {
	return bytes.TrimPrefix(raw, utf8BOM)
}

// textLine is one line of text: text[start:end] holds it without its LF and a CR right before that LF, and next is
// where the line after it starts. A lone CR is an ordinary byte and does not end a line (OQ-15).
type textLine struct {
	start, end, next int
}

// lineAt returns the line that starts at start, which must be inside text.
func lineAt(text []byte, start int) textLine {
	lf := bytes.IndexByte(text[start:], '\n')
	if lf < 0 {
		return textLine{start: start, end: len(text), next: len(text)}
	}
	end := start + lf
	if end > start && text[end-1] == '\r' {
		end--
	}
	return textLine{start: start, end: end, next: start + lf + 1}
}

// position returns the 1-based line and 1-based byte column of offset in text (OQ-13).
func position(text []byte, offset int) (line, column int) {
	before := text[:offset]
	return bytes.Count(before, []byte{'\n'}) + 1, offset - (bytes.LastIndexByte(before, '\n') + 1) + 1
}
