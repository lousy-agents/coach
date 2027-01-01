package noshow

import "strings"

// maxVariableBytes bounds how far back the start of a variable is looked for, so that a hostile command takes no more work
// than its length.
const maxVariableBytes = 256

// variableAtEnd returns the name of the variable that text ends in, and where it starts, when it is written in braces with or without a text for when it is
// not set, as in ${CLAUDE_PROJECT_DIR:-$(pwd)}.
func variableAtEnd(text string) (name string, start int, isVariable bool) {
	if !strings.HasSuffix(text, "}") {
		return "", 0, false
	}
	skipped := max(0, len(text)-maxVariableBytes)
	text = text[skipped:]
	depth := 0
	for at := len(text) - 1; at > 0; at-- {
		switch text[at] {
		case '}':
			depth++
		case '{':
			depth--
		}
		if depth == 0 {
			inside := text[at+1 : len(text)-1]
			return inside[:nameLength(inside)], skipped + at - 1, text[at-1] == '$'
		}
	}
	return "", 0, false
}

// nameLength returns how many bytes at the start of text can be the name of a variable.
func nameLength(text string) int {
	end := strings.IndexFunc(text, func(c rune) bool {
		return c != '_' && (c < '0' || c > '9') && (c < 'A' || c > 'Z') && (c < 'a' || c > 'z')
	})
	if end < 0 {
		return len(text)
	}
	return end
}
