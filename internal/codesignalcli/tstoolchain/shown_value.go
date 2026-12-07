package tstoolchain

import "unicode/utf8"

// maxShownValueRunes is the longest a declared range or an installed version is when a report echoes it. A real one is a few
// dozen characters, so a longer one is the repository's, not the compiler's, and is shown cut.
const maxShownValueRunes = 100

// shownValue is a value a repository or its install supplies, cut to maxShownValueRunes with an ellipsis, for a report to
// echo. The full value is still what decisions are made on.
func shownValue(value string) string {
	if utf8.RuneCountInString(value) <= maxShownValueRunes {
		return value
	}
	cut := 0
	for count := 0; count < maxShownValueRunes; count++ {
		_, size := utf8.DecodeRuneInString(value[cut:])
		cut += size
	}
	return value[:cut] + "…"
}
