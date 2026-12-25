package doctor

import "bytes"

// markdownFence is the opening of a fenced block: its character and how many of them.
type markdownFence struct {
	char   byte
	length int
}

// fenceOpening returns the fence text opens, and false when it opens none: three or more backticks or tildes, with no
// backtick after a run of backticks, which would make it a code span.
func fenceOpening(text []byte) (markdownFence, bool) {
	fence := markdownFence{length: runLength(text)}
	if fence.length < 3 {
		return markdownFence{}, false
	}
	fence.char = text[0]
	if fence.char != '~' && (fence.char != '`' || bytes.IndexByte(text[fence.length:], '`') >= 0) {
		return markdownFence{}, false
	}
	return fence, true
}

// closedBy reports a line that closes the fence: its character, at least as many of them, and nothing after.
func (f markdownFence) closedBy(line *markdownLine) bool {
	text := line.rest()
	length := runLength(text)
	return line.indent() < tabStop && length >= f.length && text[0] == f.char && isBlankText(text[length:])
}

// runLength returns how many times text's first byte repeats from its start.
func runLength(text []byte) int {
	length := 0
	for length < len(text) && text[length] == text[0] {
		length++
	}
	return length
}

func isBlankText(text []byte) bool { return len(bytes.Trim(text, " \t")) == 0 }

// isHeadingLine reports a heading that starts with one to six # and then a space, a tab or the end of the line.
func isHeadingLine(text []byte) bool {
	if len(text) == 0 || text[0] != '#' {
		return false
	}
	level := runLength(text)
	return level <= 6 && (level == len(text) || isSpaceOrTab(text[level]))
}

// isUnderline reports a line of = or - alone, which makes the paragraph above it a heading.
func isUnderline(text []byte) bool {
	return len(text) > 0 && (text[0] == '=' || text[0] == '-') && isBlankText(text[runLength(text):])
}

// isRuleLine reports a thematic break: three or more of one of *, - and _, with spaces and tabs between them.
func isRuleLine(text []byte) bool {
	if len(text) == 0 || bytes.IndexByte([]byte("*-_"), text[0]) < 0 {
		return false
	}
	marks := 0
	for _, c := range text {
		switch {
		case c == text[0]:
			marks++
		case !isSpaceOrTab(c):
			return false
		}
	}
	return marks >= 3
}
