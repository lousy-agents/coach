package doctor

import "bytes"

var cdataOpening = []byte("<![CDATA[")

// inlineHTML finds the HTML and the <address> links inside one paragraph. missing holds each closing mark that no later
// text has, so the paragraph is searched for it once however many openers it has.
type inlineHTML struct {
	text    []byte
	charge  func(int) bool
	missing map[string]bool
}

// lengthAt returns the length of the tag, comment, instruction, declaration, CDATA section or <address> link that starts
// with the < at at, or 0.
func (h *inlineHTML) lengthAt(at int) int {
	h.charge(markWork)
	text := h.text[at:]
	switch {
	case len(text) < 2:
		return 0
	case bytes.HasPrefix(text, commentOpening):
		if h.endAfter(at, commentClosing) == 0 {
			return 0
		}
		return commentLength(text)
	case bytes.HasPrefix(text, cdataOpening):
		return h.endAfter(at, []byte("]]>"))
	case text[1] == '?':
		return h.endAfter(at, []byte("?>"))
	case text[1] == '!':
		if len(text) < 3 || !isASCIILetter(text[2]) {
			return 0
		}
		return h.endAfter(at, []byte(">"))
	}
	if length := addressLength(text); length > 0 {
		return length
	}
	return htmlTagLength(text)
}

// endAfter returns how far past at the first closing after at's opener ends, or 0.
func (h *inlineHTML) endAfter(at int, closing []byte) int {
	if h.missing[string(closing)] {
		return 0
	}
	found := bytes.Index(h.text[at+2:], closing)
	if found < 0 {
		h.missing[string(closing)] = true
		h.charge(len(h.text) - at)
		return 0
	}
	return 2 + found + len(closing)
}
