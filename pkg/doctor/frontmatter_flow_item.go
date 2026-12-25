package doctor

import "bytes"

// parseFlowItem reads one string item of a flow list, starting at start, and returns where it ends.
func parseFlowItem(text []byte, start, end int, tick func() bool) (frontmatterString, int, frontmatterProblem) {
	if c := text[start]; c == '"' || c == '\'' {
		return parseQuoted(text, start, end, tick)
	}
	if reason, bad := valueStartProblem(text, start, end); bad {
		return frontmatterString{}, 0, frontmatterProblem{offset: start, reason: reason}
	}
	stop := flowPlainEnd(text, start, end, tick)
	value := bytes.TrimRight(text[start:stop], " \t")
	switch {
	case holdsFlowBracket(value):
		return frontmatterString{}, 0, frontmatterProblem{offset: start, reason: ReasonInvalidScalar}
	case looksLikeMapping(value) || isCoreNull(value) || isCoreNonString(value):
		return frontmatterString{}, 0, frontmatterProblem{offset: start, reason: ReasonNotAString}
	}
	return frontmatterString{text: value, offset: start, end: start + len(value)}, stop, frontmatterProblem{}
}

// flowPlainEnd returns where a plain item of a flow list ends: at a comma, a closing bracket, a # after a space or a
// tab, or the end of the line. Where tick ends the scan, the item is empty.
func flowPlainEnd(text []byte, start, end int, tick func() bool) int {
	ticker := newScanTicker(start, tick)
	for i := start; i < end; i++ {
		if !ticker.at(i) {
			return start
		}
		switch c := text[i]; {
		case c == ',' || c == ']':
			return i
		case c == '#' && i > start && isSpaceOrTab(text[i-1]):
			return i
		}
	}
	return end
}

// holdsFlowBracket reports a value holding [, ], { or }, which YAML reads as flow syntax inside a flow list. It looks
// for each with bytes.IndexByte, which is fast over a value as long as the file, unlike a loop over a set of bytes
// (review round 2, R2-M1).
func holdsFlowBracket(value []byte) bool {
	for _, c := range []byte("[]{}") {
		if bytes.IndexByte(value, c) >= 0 {
			return true
		}
	}
	return false
}
