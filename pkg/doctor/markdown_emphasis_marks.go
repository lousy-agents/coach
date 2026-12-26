package doctor

import (
	"unicode"
	"unicode/utf8"
)

// newEmphasisMark returns the run of * or _ at at in text, and whether it can open and close emphasis, which depends on
// the characters around it (CommonMark 0.31, "left-flanking" and "right-flanking").
func newEmphasisMark(text []byte, at int) emphasisMark {
	size := runLength(text[at:])
	before, _ := utf8.DecodeLastRune(text[:at])
	after, _ := utf8.DecodeRune(text[at+size:])
	spaceBefore, spaceAfter := at == 0 || unicode.IsSpace(before), at+size == len(text) || unicode.IsSpace(after)
	markBefore, markAfter := !spaceBefore && isMarkdownPunctuation(before), !spaceAfter && isMarkdownPunctuation(after)
	left := !spaceAfter && (!markAfter || spaceBefore || markBefore)
	right := !spaceBefore && (!markBefore || spaceAfter || markAfter)
	mark := emphasisMark{length: size, size: size, char: text[at], opens: left, closes: right}
	if mark.char == '_' {
		mark.opens, mark.closes = left && (!right || markBefore), right && (!left || markAfter)
	}
	return mark
}

func isMarkdownPunctuation(r rune) bool { return unicode.IsPunct(r) || unicode.IsSymbol(r) }
