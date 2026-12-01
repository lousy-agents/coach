package semantics

// The pieces of an HTML character reference the upstream grammar recognises inside a JSX attribute string.

// The longest bodies the grammar accepts in a reference: the letters of a named one, the digits of a decimal one and
// the digits of a hexadecimal one. A longer body is not a reference, so the ampersand before it is rejected (measured
// against tree-sitter-typescript 0.23.2 through gotreesitter v0.58.0, GitHub issue #1082).
const (
	maxNamedReferenceLetters  = 30
	maxDecimalReferenceDigits = 5
	maxHexReferenceDigits     = 6
)

// validNamedReference is whether the letters that start at from, up to end, are a named character reference: one to the
// longest number of letters, then a semicolon.
func validNamedReference(content []byte, from, end int) bool {
	lettersEnd := runOf(content, from, end, isASCIILetter)
	return lettersEnd-from <= maxNamedReferenceLetters && endsWithSemicolon(content, lettersEnd, end)
}

// validNumericReference is whether the bytes from digits, up to end, begin with the digits of a numeric character
// reference and its semicolon: one to five decimal digits, or an x and one to six hexadecimal digits.
func validNumericReference(content []byte, from, end int) bool {
	isDigits, longest := isASCIIDigit, maxDecimalReferenceDigits
	if from < end && (content[from] == 'x' || content[from] == 'X') {
		from++
		isDigits, longest = isASCIIHexDigit, maxHexReferenceDigits
	}
	digitsEnd := runOf(content, from, end, isDigits)
	return digitsEnd > from && digitsEnd-from <= longest && endsWithSemicolon(content, digitsEnd, end)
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
