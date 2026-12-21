package doctor

// YAML 1.2's core schema resolves these plain scalars to something other than a string. YAML 1.1's yes, no, on and
// off are not among them, so they stay strings, as YAML 1.2 and the TypeScript doctor read them.

func isCoreNull(v []byte) bool {
	switch string(v) {
	case "", "~", "null", "Null", "NULL":
		return true
	}
	return false
}

func isCoreBool(v []byte) bool {
	switch string(v) {
	case "true", "True", "TRUE", "false", "False", "FALSE":
		return true
	}
	return false
}

// isCoreInt matches [-+]?[0-9]+, 0o[0-7]+ and 0x[0-9a-fA-F]+. It reads v in place, since a value may be as long as
// the file (review round 2, R2-M1).
func isCoreInt(v []byte) bool {
	switch {
	case len(v) > 2 && string(v[:2]) == "0o":
		return allBytes(v[2:], isOctalDigit)
	case len(v) > 2 && string(v[:2]) == "0x":
		return allBytes(v[2:], isHexDigit)
	}
	return allBytes(withoutSign(v), isDigit)
}

func withoutSign(v []byte) []byte {
	if len(v) > 0 && (v[0] == '-' || v[0] == '+') {
		return v[1:]
	}
	return v
}

// allBytes reports a non-empty v whose every byte is.
func allBytes(v []byte, is func(byte) bool) bool {
	return len(v) > 0 && allBytesOrEmpty(v, is)
}

func allBytesOrEmpty(v []byte, is func(byte) bool) bool {
	for _, c := range v {
		if !is(c) {
			return false
		}
	}
	return true
}

func isDigit(c byte) bool      { return '0' <= c && c <= '9' }
func isOctalDigit(c byte) bool { return '0' <= c && c <= '7' }
func isHexDigit(c byte) bool   { return isDigit(c) || ('a' <= c && c <= 'f') || ('A' <= c && c <= 'F') }
