package doctor

import (
	"strconv"
	"unicode/utf8"
)

// applyToEntryBytes is how many bytes encoding/json's Marshal writes for fact, compactly. The library may not call
// Marshal itself, which could reach a caller's type, so it counts the same bytes; a spec checks the two agree.
func applyToEntryBytes(fact ApplyToFact) int64 {
	return applyToPathBytes(fact.Path) + applyToValuesBytes(fact.Values, fact.ValuesLeftOut, fact.LeftOut)
}

// applyToPathBytes is the part of an entry's bytes its path takes, which differs at each path a link gives one file.
func applyToPathBytes(path string) int64 {
	return int64(len(`{"path":,`) + jsonStringBytes(path))
}

// applyToValuesBytes is the rest of an entry's bytes, which one file's values decide wherever it is reached, so the
// run counts them once for the file (review round 2, R2-H1).
func applyToValuesBytes(values []RepositoryText, valuesLeftOut int, leftOut bool) int64 {
	n := len(`"values":[],"values_left_out":,"left_out":}`) + len(strconv.Itoa(valuesLeftOut)) + len(strconv.FormatBool(leftOut))
	for i, value := range values {
		n += len(`{"text":,"truncated":}`) + jsonStringBytes(value.Text) + len(strconv.FormatBool(value.Truncated))
		if i > 0 {
			n++
		}
	}
	return int64(n)
}

// jsonStringBytes is how many bytes encoding/json writes for s, quotes included, with its default HTML escaping. s is
// always valid UTF-8: a path the walk admits is, and a value is converted before it is copied (repositoryText), so
// there is no invalid byte to count, which Go 1.26 writes as \ufffd and Go 1.27 as the three bytes of U+FFFD (review
// round 2, R2-L7).
func jsonStringBytes(s string) int {
	n := 2
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		n += jsonRuneBytes(r, size)
		i += size
	}
	return n
}

func jsonRuneBytes(r rune, size int) int {
	switch {
	case r == '"' || r == '\\' || r == '\b' || r == '\f' || r == '\n' || r == '\r' || r == '\t':
		return 2
	case r < 0x20 || r == '<' || r == '>' || r == '&' || r == '\u2028' || r == '\u2029':
		return len(`\u0000`)
	}
	return size
}
