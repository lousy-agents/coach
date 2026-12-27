package doctor

import "bytes"

var codeTag = []byte("code")

// hiddenHTMLLength returns the length of the comment, or the element of verbatimTags or <code>, that text, which starts with a
// <, starts with, or 0.
func hiddenHTMLLength(text []byte) int {
	if bytes.HasPrefix(text, commentOpening) {
		if length := commentLength(text); length > 0 {
			return length
		}
		return len(text)
	}
	name := tagNameAt(text)
	if len(name) == 0 || text[1] == '/' || verbatimTagAt(name) != len(name) && !bytes.EqualFold(name, codeTag) {
		return 0
	}
	for at := 1 + len(name); ; at += len("</") {
		next := bytes.Index(text[at:], []byte("</"))
		if next < 0 {
			return len(text)
		}
		at += next
		if bytes.EqualFold(tagNameAt(text[at:min(len(text), at+2+len(name)+1)]), name) {
			return at
		}
	}
}
