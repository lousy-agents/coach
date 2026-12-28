package conformance

import (
	"errors"
	"strconv"
	"unicode/utf16"
	"unicode/utf8"
)

// checkCaseSpecText refuses case.json text that encoding/json would change without an error: bytes that are not
// UTF-8, and a \u escape that is half of a surrogate pair, both of which decode to U+FFFD. A case written to stage
// such bytes would otherwise stage U+FFFD and pass against the wrong tree.
func checkCaseSpecText(raw []byte) error {
	if !utf8.Valid(raw) {
		return errors.New("case.json is not valid UTF-8; declare bytes that are not UTF-8 with content_base64")
	}
	if hasUnpairedSurrogateEscape(string(raw)) {
		return errors.New(`case.json holds a \u escape that is not a whole character, which decoding would turn into U+FFFD`)
	}
	return nil
}

// hasUnpairedSurrogateEscape scans JSON text for \u escapes in the surrogate range that do not form a high-then-low
// pair. A backslash outside a string is invalid JSON, which decoding refuses on its own, so the scan need not track
// strings.
func hasUnpairedSurrogateEscape(text string) bool {
	for i := 0; i < len(text); i++ {
		if text[i] != '\\' || i+1 >= len(text) {
			continue
		}
		if text[i+1] != 'u' {
			i++
			continue
		}
		first, ok := escapedUnit(text, i)
		switch {
		case !ok || !utf16.IsSurrogate(rune(first)):
		case first >= 0xDC00:
			return true
		default:
			second, ok := escapedUnit(text, i+6)
			if !ok || second < 0xDC00 || second > 0xDFFF {
				return true
			}
			i += 6
		}
		i += 5
	}
	return false
}

// escapedUnit reads the UTF-16 unit of a \uXXXX escape that starts at i.
func escapedUnit(text string, i int) (uint64, bool) {
	if i+6 > len(text) || text[i] != '\\' || text[i+1] != 'u' {
		return 0, false
	}
	unit, err := strconv.ParseUint(text[i+2:i+6], 16, 16)
	return unit, err == nil
}
