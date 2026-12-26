package doctor

import (
	"bytes"
	"unicode"
	"unicode/utf8"
)

// isBlankMemory reports text that gives Claude Code nothing to load: only white space and whole HTML comments, each at
// the start of a line, at most three spaces in, or right after another. A comment that never closes, or with text after
// it on its line, is text (Claude Code 2.1.358). Text it is not sure of is not blank.
func isBlankMemory(text []byte, tick func() bool) bool {
	meter := workMeter{tick: tick}
	for at := 0; ; {
		start := at + blankLength(text[at:])
		if !meter.charge(start - at + 1) {
			return false
		}
		if start == len(text) {
			return true
		}
		length := closedCommentLength(text[start:])
		if length == 0 || !startsComment(text, at, start) || !meter.charge(length) {
			return false
		}
		at = start + length
	}
}

// blankLength is how many bytes of white space, as JavaScript's trim takes it, text starts with.
func blankLength(text []byte) int {
	length := 0
	for length < len(text) {
		char, size := utf8.DecodeRune(text[length:])
		if char != '\ufeff' && (!unicode.IsSpace(char) || char == '\u0085') {
			break
		}
		length += size
	}
	return length
}

// closedCommentLength is the length of the HTML comment text starts with, or 0 when it starts with none that closes. To
// Claude Code <!--> and <!---> are not comments here.
func closedCommentLength(text []byte) int {
	if !bytes.HasPrefix(text, commentOpening) {
		return 0
	}
	length := commentLength(text)
	if length < len(commentOpening)+len(commentClosing) {
		return 0
	}
	return length
}

// startsComment reports whether the white space text[from:to] leaves what follows at the start of a line, at most three
// spaces in, or right after the comment that ends at from.
func startsComment(text []byte, from, to int) bool {
	line := bytes.LastIndexByte(text[from:to], '\n')
	if line < 0 && from > 0 {
		return true
	}
	indent := text[from+line+1 : to]
	return len(indent) <= 3 && len(bytes.Trim(indent, " ")) == 0
}
