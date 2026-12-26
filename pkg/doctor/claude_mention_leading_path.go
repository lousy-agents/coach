package doctor

import (
	"bytes"
	"strings"
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// leadingPath returns the start of text up to white space or a mark that few paths hold, without what follows its last
// letter or digit. [id] and a variable for a folder at the start are parts of a path.
func leadingPath(text []byte) []byte {
	end := 0
	for _, variable := range []string{projectFolderVariable, skillFolderVariable} {
		if bytes.HasPrefix(text, []byte(variable)) {
			end = len(variable)
		}
	}
	for end < len(text) {
		length := pathPartLength(text[end:])
		if length == 0 {
			break
		}
		end += length
	}
	return bytes.TrimRightFunc(text[:end], func(r rune) bool { return isNoWordCharacter(r) && r != ']' || r == '_' })
}

// pathPartLength returns how many bytes the next part of a path at the start of text takes: a character, or a name in
// brackets. It is 0 for white space or a mark.
func pathPartLength(text []byte) int {
	r, size := utf8.DecodeRune(text)
	switch {
	case r == '[':
		return bytes.IndexByte(text[:min(len(text), maxBracketedName)], ']') + 1
	case r >= utf8.RuneSelf, jstext.IsSpace(r), strings.IndexByte("()<>]{}\"'`*|,;:#@~", byte(r)) >= 0:
		return 0
	}
	return size
}

// maxBracketedName bounds the look for the ] after a [.
const maxBracketedName = 256
