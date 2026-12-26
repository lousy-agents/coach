package doctor

// escapedLength returns 2 for a backslash and the ASCII punctuation it escapes, and 1 for any other byte.
func escapedLength(text []byte, at int) int {
	if text[at] == '\\' && at+1 < len(text) && isASCIIPunctuation(text[at+1]) {
		return 2
	}
	return 1
}

func isASCIIPunctuation(c byte) bool {
	return c > ' ' && c < 0x7F && !isASCIIAlphanumeric(c)
}

func isASCIIAlphanumeric(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}
