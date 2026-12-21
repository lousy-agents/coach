package doctor

import "bytes"

// findCodeSpans finds the code spans as the JavaScript pattern `+[^`\r\n]*`+ matches them, left to right without
// overlapping: a run of backticks, then text with no backtick or line end, then a run of backticks; a run of two or
// more with no closing run on its line is a span of its own. A span that starts inside a fenced block is left out.
func findCodeSpans(text []byte, fences []codeRegion, charge func(int) bool) ([]codeRegion, bool) {
	spans := []codeRegion{}
	fence := 0
	for from := 0; from < len(text); {
		at := bytes.IndexByte(text[from:], '`')
		if at < 0 {
			return spans, charge(len(text) - from)
		}
		start := from + at
		end, found := codeSpanEnd(text, start)
		if !charge(max(end, start+1) - from) {
			return nil, false
		}
		if !found {
			from = start + 1
			continue
		}
		for fence < len(fences) && fences[fence].end <= start {
			fence++
		}
		if fence == len(fences) || fences[fence].start > start {
			spans = append(spans, codeRegion{start: start, end: end})
		}
		from = end
	}
	return spans, true
}

// codeSpanEnd returns where the code span that starts with the backtick at start ends, and false when none starts
// there.
func codeSpanEnd(text []byte, start int) (int, bool) {
	opening := backtickRunEnd(text, start)
	body := opening
	for body < len(text) && text[body] != '`' && text[body] != '\r' && text[body] != '\n' {
		body++
	}
	if body < len(text) && text[body] == '`' {
		return backtickRunEnd(text, body), true
	}
	if opening-start >= 2 {
		return opening, true
	}
	return 0, false
}

func backtickRunEnd(text []byte, at int) int {
	for at < len(text) && text[at] == '`' {
		at++
	}
	return at
}
