package doctor

// titleLength returns the length of a definition's title that text starts inside of, its closing mark included. When that is
// missing it is not closed, and the length is all of the text, or less when nothing after it could close it.
func titleLength(text []byte, closing byte) (length int, closed bool) {
	for at := 0; at < len(text); at++ {
		switch c := text[at]; {
		case c == closing:
			return at + 1, true
		case c == '(' && closing == ')':
			return at, false
		case c == '\\' && at+1 < len(text) && text[at+1] == '"':
			at++
		}
	}
	return len(text), false
}

// titleClosing returns the mark that ends a title that starts with opening, or 0 when none does.
func titleClosing(opening byte) byte {
	switch opening {
	case '(':
		return ')'
	case '"', '\'':
		return opening
	}
	return 0
}

// nextLineAt returns where the next line starts when the line ends at at, or -1.
func nextLineAt(text []byte, at int) int {
	switch {
	case at == len(text):
		return at
	case text[at] == '\n':
		return at + 1
	}
	return -1
}
