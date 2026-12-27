package doctor

import (
	"bytes"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// maxSpacedWords bounds the words after a mention that the run reads as more of its path.
const maxSpacedWords = 4

// readSpaced notes a mention whose path goes on after a space, where that is the path of a file, as in @docs/my notes.md.
// Claude Code ends the path at the space.
func (r *mentionReader) readSpaced(token mentionToken) (found, ok bool) {
	end := r.wordEnd(token.end)
	for range maxSpacedWords {
		if end >= len(r.text) || r.text[end] != ' ' {
			break
		}
		end = r.wordEnd(end + 1)
		written := bytes.TrimRightFunc(r.text[token.start+1:end], isNoWordCharacter)
		longer := newMentionToken(token.start, token.start+1+len(written), withoutFragment(written))
		if isFile, ok := r.isThere(placed(longer.path, r.skillFolder)); isFile || !ok {
			r.note(mentionSpaced, longer, longer.path)
			return true, ok
		}
	}
	return false, true
}

// wordEnd returns where the word that text[from:] starts with ends.
func (r *mentionReader) wordEnd(from int) int {
	length := bytes.IndexFunc(r.text[from:min(len(r.text), from+maxImportTargetBytes)], jstext.IsSpace)
	if length < 0 {
		return len(r.text)
	}
	return from + length
}
