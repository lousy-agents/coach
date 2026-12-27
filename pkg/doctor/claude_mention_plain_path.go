package doctor

import (
	"bytes"
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// plain reads a path that ends at white space. Claude Code leaves out what follows its last ASCII letter, digit or _.
func (s *mentionScan) plain(at int) (mentionToken, bool) {
	end := s.runEnd(at + 1)
	written := bytes.TrimRightFunc(s.text[at+1:end], isNoWordCharacter)
	if len(written) == 0 {
		return mentionToken{}, false
	}
	token := newMentionToken(at, at+1+len(written), withoutFragment(written))
	if s.isEscapedSpace(end) {
		token.spaced = s.spacedPath(at+1, end)
	}
	return token, true
}

func (s *mentionScan) isEscapedSpace(at int) bool {
	return at < len(s.text) && s.text[at] == ' ' && s.text[at-1] == '\\'
}

func (s *mentionScan) spacedPath(from, end int) string {
	for s.isEscapedSpace(end) && end-from < maxImportTargetBytes {
		end = s.runEnd(end + 1)
	}
	written := bytes.TrimRightFunc(s.text[from:end], isNoWordCharacter)
	return keptPath(bytes.ReplaceAll(withoutFragment(written), []byte(`\ `), []byte(" ")))
}

func (s *mentionScan) runEnd(from int) int {
	end := from
	for end < len(s.text) {
		r, size := utf8.DecodeRune(s.text[end:])
		if jstext.IsSpace(r) {
			break
		}
		end += size
	}
	s.charge(end - from)
	return end
}
