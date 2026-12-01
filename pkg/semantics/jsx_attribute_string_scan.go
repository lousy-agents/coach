package semantics

func skipSpaces(content []byte, from int) int {
	for from < len(content) && (content[from] == ' ' || content[from] == '\t' || content[from] == '\n' || content[from] == '\r') {
		from++
	}
	return from
}

// closingQuote is the offset of the quote that closes the string opened at open, or -1 when the string is not closed.
func closingQuote(content []byte, open int) int {
	for j := open + 1; j < len(content); j++ {
		if content[j] == content[open] {
			return j
		}
	}
	return -1
}
