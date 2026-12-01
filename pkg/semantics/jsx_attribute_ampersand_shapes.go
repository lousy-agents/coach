package semantics

// rejectedAttributeAmpersands is the offsets of the ampersands the upstream grammar rejects in what looks like a JSX
// attribute string: a quoted string right after an equals sign. An ampersand that ends the string, or that is followed
// by letters that no semicolon completes, is rejected; a numeric or complete named entity, an ampersand followed by a
// space, a digit or another ampersand, and anything outside such a string are accepted, so they are not candidates.
func rejectedAttributeAmpersands(content []byte) []int {
	var offsets []int
	for i := 0; i < len(content); i++ {
		if content[i] != '=' {
			continue
		}
		open := skipSpaces(content, i+1)
		if open >= len(content) || (content[open] != '"' && content[open] != '\'') {
			continue
		}
		end := closingQuote(content, open)
		if end < 0 {
			break
		}
		offsets = append(offsets, rejectedAmpersandsIn(content, open+1, end)...)
		i = end
	}
	return offsets
}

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

func rejectedAmpersandsIn(content []byte, from, end int) []int {
	var offsets []int
	for k := from; k < end; k++ {
		if content[k] != '&' {
			continue
		}
		runEnd := runOf(content, k, end, func(b byte) bool { return b == '&' })
		if (runEnd-k)%2 == 1 && rejectedLoneAmpersand(content, runEnd, end) {
			offsets = append(offsets, runEnd-1)
		}
		k = runEnd - 1
	}
	return offsets
}

// rejectedLoneAmpersand is whether an ampersand that ends at after, in a string that ends at end, is one the upstream
// grammar rejects. Ampersands in a row pair off and are accepted; the one that is left over is rejected when it ends the
// string, when letters follow it that no semicolon completes, or when a hash follows it that no digits and semicolon
// complete.
func rejectedLoneAmpersand(content []byte, after, end int) bool {
	if after == end {
		return true
	}
	switch next := content[after]; {
	case isASCIILetter(next):
		return !endsWithSemicolon(content, runOf(content, after, end, isASCIILetter), end)
	case next == '#':
		return !validNumericReference(content, after+1, end)
	}
	return false
}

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
