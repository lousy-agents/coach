package doctor

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// leadingPath returns the start of text up to white space or a mark that few paths hold, without what follows its last
// letter or digit. A name in brackets, one that starts with @, a letter of any script, and a variable for a folder at the
// start are parts of a path.
func leadingPath(text []byte) []byte {
	end := 0
	for _, variable := range []string{projectFolderVariable, skillFolderVariable} {
		if bytes.HasPrefix(text, []byte(variable)) {
			end = len(variable)
		}
	}
	for end < len(text) {
		length := pathPartLength(text, end)
		if length == 0 {
			break
		}
		end += length
	}
	return trimmedPath(text[:end])
}

func trimmedPath(path []byte) []byte {
	return bytes.TrimRightFunc(path, func(r rune) bool { return isNoWordCharacter(r) && r != ']' && r != ')' || r == '_' })
}

// pathPartLength returns how many bytes the part of a path at text[at:] takes: a character, or a name in brackets. It is 0
// for white space or a mark.
func pathPartLength(text []byte, at int) int {
	r, size := utf8.DecodeRune(text[at:])
	switch {
	case r == '[':
		return bracketedLength(text[at:], ']')
	case r == '(':
		return bracketedLength(text[at:], ')')
	case r == '@' && at > 0 && text[at-1] == '/', unicode.In(r, unicode.L, unicode.M, unicode.N):
		return size
	case r >= utf8.RuneSelf, jstext.IsSpace(r), strings.IndexByte("<>]){}\"'`*|,;:#@~", byte(r)) >= 0:
		return 0
	}
	return size
}

// maxBracketedName bounds the look for the end of a name in brackets.
const maxBracketedName = 256

// bracketedLength returns the length of the name in brackets at the start of text, such as [id] or (auth), or 0 where it
// has no end.
func bracketedLength(text []byte, end byte) int {
	return bytes.IndexByte(text[:min(len(text), maxBracketedName)], end) + 1
}

// shorterPaths returns the starts of path, a leading path, that may be the path that the text means, as pathEnds takes
// them: those before a letter or a bracket that a sentence may go on with, as in docs/x.md(see) or in a script without
// spaces.
func shorterPaths(path string) []string {
	ends := pathEnds(len(path)-1, func(at int) bool {
		return (path[at] == '(' || path[at] == '[' || path[at] >= utf8.RuneSelf) && isASCIIAlphanumeric(path[at-1])
	})
	shorter := make([]string, 0, len(ends))
	for _, end := range ends {
		shorter = append(shorter, path[:end])
	}
	return shorter
}
