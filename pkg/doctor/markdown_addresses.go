package doctor

// maxSchemeLength is the longest scheme CommonMark lets an <address> link have.
const maxSchemeLength = 32

// addressLength returns the length of the <address> link text starts with, a web address such as <https://example.com>
// or an email address, or 0.
func addressLength(text []byte) int {
	end := 1
	for end < len(text) && text[end] > ' ' && text[end] != '<' && text[end] != '>' {
		end++
	}
	if end == len(text) || text[end] != '>' {
		return 0
	}
	address := text[1:end]
	if scheme := schemeLength(address); scheme >= 2 && scheme <= maxSchemeLength || isEmailAddress(address) {
		return end + 1
	}
	return 0
}

// schemeLength returns the length of the scheme before address's first colon, or 0.
func schemeLength(address []byte) int {
	for i, c := range address {
		switch {
		case c == ':':
			return i
		case isASCIILetter(c), i > 0 && (isDigit(c) || c == '+' || c == '.' || c == '-'):
		default:
			return 0
		}
	}
	return 0
}
