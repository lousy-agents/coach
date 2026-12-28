package noshow

import "bytes"

// readDefinition reads what follows a link definition's colon, which ends at at: an address and an optional title, with nothing
// after them on the line. It returns where the next line starts, or -1 when this is no definition, and how far a definition
// has come that more lines could add to. It reads as Claude Code does, not as CommonMark: any text with no space in it is an
// address, such as `code` or note), and so is all from a < to a > that ends the line.
func readDefinition(text []byte, at int) (end int, soFar definitionLines) {
	at = afterSpaces(text, at)
	switch {
	case at == len(text):
		return -1, definitionLines{state: beforeTarget}
	case text[at] == '\n':
		at = afterIndent(text, at+1)
	}
	if at == len(text) || text[at] != '<' {
		target := at + inkLength(text[at:])
		if target == at {
			return -1, definitionLines{}
		}
		return afterDefinitionTarget(text, target)
	}
	end, soFar = -1, definitionLines{}
	for line := endOfLine(text, at); end < 0; {
		length := bytes.IndexByte(text[at:line], '>')
		if length < 0 {
			break
		}
		at += length + 1
		next, open := afterDefinitionTarget(text, at)
		if open.state != noDefinition || next >= 0 {
			end, soFar = next, open
		}
	}
	return end, soFar
}

// inkLength is how many bytes text starts with before any white space, as JavaScript's \s takes it.
func inkLength(text []byte) int {
	length := 0
	for length < len(text) && blankLength(text[length:]) == 0 {
		length++
	}
	return length
}

func afterSpaces(text []byte, at int) int {
	for at < len(text) && text[at] == ' ' {
		at++
	}
	return at
}

func afterIndent(text []byte, at int) int {
	for at < len(text) && isSpaceOrTab(text[at]) {
		at++
	}
	return at
}
