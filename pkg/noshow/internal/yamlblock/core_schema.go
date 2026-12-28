package yamlblock

import "strings"

// YAML 1.2's core schema resolves these plain scalars to something other than a string. YAML 1.1's yes, no, on and
// off are not among them, so they stay strings, as YAML 1.2 and the TypeScript doctor read them.

// isCoreNonString reports plain text that is null, a boolean or a number.
func isCoreNonString(v string) bool {
	return isCoreNull(v) || isCoreBool(v) || isCoreInt(v) || isCoreFloat(v)
}

func isCoreNull(v string) bool {
	switch v {
	case "", "~", "null", "Null", "NULL":
		return true
	}
	return false
}

func isCoreBool(v string) bool {
	switch v {
	case "true", "True", "TRUE", "false", "False", "FALSE":
		return true
	}
	return false
}

// isCoreInt matches [-+]?([0-9]+|0o[0-7]+|0x[0-9a-fA-F]+): YAML takes no sign before the last two, and Bun does.
func isCoreInt(v string) bool {
	v = withoutSign(v)
	if digits, found := strings.CutPrefix(v, "0o"); found {
		return allBytes(digits, isOctalDigit)
	}
	if digits, found := strings.CutPrefix(v, "0x"); found {
		return allBytes(digits, isHexDigit)
	}
	return allBytes(v, isDigit)
}

func withoutSign(v string) string {
	if len(v) > 0 && (v[0] == '-' || v[0] == '+') {
		return v[1:]
	}
	return v
}

// allBytes reports a non-empty v whose every byte is.
func allBytes(v string, is func(byte) bool) bool {
	return len(v) > 0 && allBytesOrEmpty(v, is)
}

func allBytesOrEmpty(v string, is func(byte) bool) bool {
	for _, c := range []byte(v) {
		if !is(c) {
			return false
		}
	}
	return true
}

func isDigit(c byte) bool      { return '0' <= c && c <= '9' }
func isOctalDigit(c byte) bool { return '0' <= c && c <= '7' }
func isHexDigit(c byte) bool   { return isDigit(c) || ('a' <= c && c <= 'f') || ('A' <= c && c <= 'F') }
