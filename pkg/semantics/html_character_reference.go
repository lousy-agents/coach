package semantics

// The pieces of an HTML character reference the upstream grammar recognises inside a JSX attribute string.

// validNumericReference is whether the bytes from digits, up to end, begin with the digits of a numeric character
// reference and its semicolon: decimal digits, or an x and hexadecimal digits.
func validNumericReference(content []byte, from, end int) bool {
	isDigits := isASCIIDigit
	if from < end && (content[from] == 'x' || content[from] == 'X') {
		from++
		isDigits = isASCIIHexDigit
	}
	digitsEnd := runOf(content, from, end, isDigits)
	return digitsEnd > from && endsWithSemicolon(content, digitsEnd, end)
}

func endsWithSemicolon(content []byte, at, end int) bool { return at < end && content[at] == ';' }

// runOf is the offset where the run of bytes satisfying in, starting at from, ends before end.
func runOf(content []byte, from, end int, in func(byte) bool) int {
	for from < end && in(content[from]) {
		from++
	}
	return from
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIDigit(b byte) bool { return b >= '0' && b <= '9' }

func isASCIIHexDigit(b byte) bool {
	return isASCIIDigit(b) || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
}
