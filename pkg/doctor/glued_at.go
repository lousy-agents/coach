package doctor

import (
	"bytes"
	"unicode"
	"unicode/utf8"
)

// mayGlue reports whether an @ right after text may start a mention or an import all the same: after a character that people
// put there, such as a bracket, a quote or a mark of emphasis, or a letter of a script that has no spaces between words. It
// leaves out :, as in npm:@scope/name, and a _ that goes on a name, as in name_@x (consensus panel round 29, Q1).
func mayGlue(text []byte) bool {
	before, size := utf8.DecodeLastRune(text)
	if before == '_' {
		opener, size := utf8.DecodeLastRune(bytes.TrimRight(text, "_"))
		return size == 0 || !unicode.IsLetter(opener) && !unicode.IsDigit(opener)
	}
	return size > 0 && (before >= utf8.RuneSelf || bytes.IndexByte([]byte("([{<>\"'*~|,;"), byte(before)) >= 0)
}
