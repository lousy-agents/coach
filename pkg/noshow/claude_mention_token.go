package noshow

import (
	"bytes"
	"regexp"
	"unicode/utf8"
)

// mentionToken is an @ and the path after it in the text of a command or skill, at text[start:end].
type mentionToken struct {
	start, end int
	// path is what Claude Code looks for. tooLong marks one longer than any file's path, cut to what a report quotes.
	path    string
	tooLong bool
	// spaced is the path as it would be if a backslash kept the space after it in the path, where one stands there.
	spaced string
	// isQuoted marks a path in double quotes.
	isQuoted bool
	// isGlued marks an @ right after a character that keeps Claude Code from reading a mention there.
	isGlued bool
}

func newMentionToken(start, end int, path []byte) mentionToken {
	return mentionToken{start: start, end: end, path: keptPath(path), tooLong: len(path) > maxImportTargetBytes}
}

// fragment is what Claude Code leaves out at the end of a path: lines, a heading, or lines and then a heading. With another #
// in it, all of it is a part of the name.
var fragment = regexp.MustCompile(`^(?:#L[0-9]+(?:-[0-9]+)?)?(?:#[^#]*)?$`)

// withoutFragment returns path without the fragment after it, such as #L10-20, unless it starts with that.
func withoutFragment(path []byte) []byte {
	if at := bytes.IndexByte(path, '#'); at > 0 && fragment.Match(path[at:]) {
		return path[:at]
	}
	return path
}

func isNoWordCharacter(r rune) bool {
	return r >= utf8.RuneSelf || !isASCIIAlphanumeric(byte(r)) && r != '_'
}
