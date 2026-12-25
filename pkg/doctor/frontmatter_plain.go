package doctor

import "bytes"

// parsePlainValue reads a plain value that runs to a comment or the end of its line and passes it to emit. A colon
// followed by a space makes it a mapping, and a null, boolean or number under YAML 1.2's core schema is not a string.
func parsePlainValue(text []byte, start, end int, tick func() bool, emit func(frontmatterString) bool) (bool, frontmatterProblem) {
	value := bytes.TrimRight(text[start:plainEnd(text, start, end, tick)], " \t")
	switch {
	case looksLikeMapping(value):
		return false, frontmatterProblem{offset: start, reason: ReasonNotAString}
	case isCoreNull(value):
		return true, frontmatterProblem{}
	case isCoreNonString(value):
		return false, frontmatterProblem{offset: start, reason: ReasonNotAString}
	}
	emit(frontmatterString{text: value, offset: start, end: start + len(value)})
	return false, frontmatterProblem{}
}

// plainEnd returns where a plain value that starts at start ends: at a # after a space or a tab, or at end. Where tick
// ends the scan, the value is empty.
func plainEnd(text []byte, start, end int, tick func() bool) int {
	ticker := newScanTicker(start, tick)
	for i := start + 1; i < end; i++ {
		if !ticker.at(i) {
			return start
		}
		if text[i] == '#' && isSpaceOrTab(text[i-1]) {
			return i
		}
	}
	return end
}

func isCoreNonString(v []byte) bool {
	return isCoreBool(v) || isCoreInt(v) || isCoreFloat(v)
}
