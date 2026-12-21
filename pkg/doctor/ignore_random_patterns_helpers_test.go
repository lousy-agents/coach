package doctor_test

import (
	"math/rand/v2"
	"strings"
)

// Pieces a random pattern is made of: literal names, the same names escaped, and every wildcard git knows, some right
// next to where a "/" falls in a path, so a "?", "*" or bracket that matched a "/" would disagree with git (review
// round 1, M4).
var randomPatternSegments = []string{
	"a?b", "a*b", "a[/]b", "a[!x]b", "b*", "*b", "?b", "a?", "a*", "***", "**/**", "***.md", "a***b", "[*]*", "\\**", "[[:x]", "[a[:b]", "[[:]a]", "[a-[:alpha:]]", "[\\]]",
	"a", "b", "a.md", "*.md", "*", "**", "?", "[ab]", "[!a]*", "[^b]", "[a-c].md", "[[:alpha:]]*", "[[:digit:]]x",
	"\\#h", "\\!n", "s\\*", "q\\?", "r\\[1]", "x y", "t\\ ", "*.txt", "build", "src", "docs", "sub", "A.md", "cafe\u0301",
	"caf\u00e9", ".*", "k*p.md", "**.md", "[]", "[z-a]", "[[:nope:]]", "\\",
}

// randomIgnoreFile writes up to eight lines: patterns, some negated, anchored or folder-only, with comments, blank and
// whitespace-only lines, trailing spaces, CRLF line ends and a leading BOM among them.
func randomIgnoreFile(random *rand.Rand) string {
	var b strings.Builder
	if random.IntN(6) == 0 {
		b.WriteString("\ufeff")
	}
	for range 1 + random.IntN(8) {
		b.WriteString(randomIgnoreLine(random))
		if random.IntN(5) == 0 {
			b.WriteString("\r")
		}
		b.WriteString("\n")
	}
	return b.String()
}

func randomIgnoreLine(random *rand.Rand) string {
	switch random.IntN(12) {
	case 0:
		return "# a comment"
	case 1:
		return strings.Repeat(" ", random.IntN(3))
	}
	var b strings.Builder
	if random.IntN(4) == 0 {
		b.WriteString("!")
	}
	if random.IntN(4) == 0 {
		b.WriteString("/")
	}
	for i := range 1 + random.IntN(3) {
		if i > 0 {
			b.WriteString("/")
		}
		b.WriteString(randomPatternSegments[random.IntN(len(randomPatternSegments))])
	}
	if random.IntN(4) == 0 {
		b.WriteString("/")
	}
	b.WriteString(strings.Repeat(" ", random.IntN(2)))
	return b.String()
}
