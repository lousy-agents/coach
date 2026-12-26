package doctor

import (
	"bytes"
	"strings"
)

// maxLinkLabelBytes is the longest label a link definition may have, as CommonMark bounds it.
const maxLinkLabelBytes = 999

// linkLabels holds the labels of a file's link definitions, as labelKey writes them.
type linkLabels map[string]bool

// labelKey returns a label as CommonMark compares labels: its case folded and its white space joined.
func labelKey(label []byte) string {
	return strings.ToLower(strings.ToUpper(strings.Join(strings.Fields(string(label)), " ")))
}

// linkLabelLength returns the length of the link label text starts with, brackets included, or 0. A label holds something
// other than white space, and no bracket but one a backslash escapes.
func linkLabelLength(text []byte) int {
	if len(text) == 0 || text[0] != '[' {
		return 0
	}
	for at := 1; at < min(len(text), maxLinkLabelBytes+2); at += escapedLength(text, at) {
		switch text[at] {
		case '[':
			return 0
		case ']':
			if len(bytes.TrimSpace(text[1:at])) == 0 {
				return 0
			}
			return at + 1
		}
	}
	return 0
}

// holdsBracket reports a bracket that no backslash escapes.
func holdsBracket(text []byte) bool {
	for at := 0; at < len(text); at += escapedLength(text, at) {
		if text[at] == '[' || text[at] == ']' {
			return true
		}
	}
	return false
}
