package doctor

func isSpaceOrTab(c byte) bool { return c == ' ' || c == '\t' }

func isDigit(c byte) bool { return '0' <= c && c <= '9' }

// hexValue returns the number that digits write in base 16, and false when one of them is no such digit.
func hexValue(digits []byte) (rune, bool) {
	var r rune
	for _, c := range digits {
		var value byte
		switch {
		case isDigit(c):
			value = c - '0'
		case 'a' <= c && c <= 'f':
			value = c - 'a' + 10
		case 'A' <= c && c <= 'F':
			value = c - 'A' + 10
		default:
			return 0, false
		}
		r = r<<4 | rune(value)
	}
	return r, true
}
