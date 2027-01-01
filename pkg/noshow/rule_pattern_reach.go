package noshow

import (
	"strings"
	"unicode"
)

// patternReach says how many of the files that a pattern is meant for it matches.
type patternReach int

const (
	reachesNone patternReach = iota
	reachesFew
	reachesAll
)

// openBracketReach says what the first pattern of a list still matches with the bracket that opens the list before it. The
// bracket opens a class that goes on to the first star or question mark, so the pattern takes the characters before that in
// any order and number: [src/* matches the folder src, and with it all files there, and [tests/*.py only names such as
// tests/test.py. With no letter before the mark, or with quotes around the pattern, it matches nothing.
func openBracketReach(pattern string) patternReach {
	inside := strings.TrimLeft(strings.TrimPrefix(pattern, "["), " ")
	if inside == "**" {
		return reachesAll
	}
	mark := strings.IndexAny(inside, "*?")
	if mark < 0 || !strings.ContainsFunc(inside[:mark], isLetterOrDigit) || strings.ContainsRune("\"'", rune(inside[0])) {
		return reachesNone
	}
	if rest := inside[mark+1:]; inside[mark] == '*' && strings.Trim(rest, "/") == "" && classHoldsItsFolder(inside[:mark]) {
		return reachesAll
	}
	return reachesFew
}

// classHoldsItsFolder reports whether every character of the first folder in characters is one that these stand for as a
// class. A dash after another character makes a range and does not stand for itself.
func classHoldsItsFolder(characters string) bool {
	if strings.ContainsAny(characters[:1], "!^") || strings.ContainsAny(characters, `[]\`) {
		return false
	}
	folder, _, _ := strings.Cut(strings.TrimLeft(strings.TrimPrefix(characters, "./"), "/"), "/")
	if strings.LastIndexByte(folder, '-') > 0 {
		return false
	}
	for i := 1; i < len(characters); i++ {
		if characters[i] == '-' && (i+1 == len(characters) || characters[i+1] < characters[i-1]) {
			return false
		}
	}
	return true
}

func isLetterOrDigit(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
