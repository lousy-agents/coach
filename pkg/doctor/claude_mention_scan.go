package doctor

import (
	"bytes"
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// mentionScan finds the @ mentions in text by Claude Code's grammar (Claude Code 2.1.358; docs/doctor/spec.md, "Mentions in
// commands and skills"). To Claude Code the text is one stretch, code and comments among it.
type mentionScan struct {
	text   []byte
	quotes quoteCursor
	// quotedTo is where the last path in quotes ends.
	quotedTo int
	charge   func(int) bool
}

// findMentions returns the tokens in text from the byte body on, at most limit of them, and whether there are more.
func findMentions(text []byte, body, limit int, charge func(int) bool) (tokens []mentionToken, leftOut bool) {
	scan := mentionScan{text: text, quotes: quoteCursor{text: text, before: -1, after: -1}, charge: charge}
	for at := body; ; at++ {
		next := bytes.IndexByte(text[at:], '@')
		if next < 0 {
			charge(len(text) - at)
			return tokens, false
		}
		at += next
		token, found := scan.tokenAt(at, body)
		if !charge(next + 1) {
			return nil, false
		}
		if !found {
			continue
		}
		if len(tokens) == limit {
			return tokens, true
		}
		tokens = append(tokens, token)
	}
}

// tokenAt reads the token whose @ is at at.
func (s *mentionScan) tokenAt(at, body int) (mentionToken, bool) {
	before, size := utf8.DecodeLastRune(s.text[body:at])
	s.quotes.moveTo(at)
	switch starts := size == 0 || jstext.IsSpace(before); {
	case at+1 < len(s.text) && s.text[at+1] == '"' && starts:
		if at < s.quotedTo {
			return mentionToken{}, false
		}
		token, found := s.quoted(at)
		if found {
			s.quotedTo = token.end
		}
		return token, found
	case s.quotes.isInPath():
	case starts:
		return s.plain(at)
	case mayGlue(before):
		return s.glued(at)
	}
	return mentionToken{}, false
}

// mayGlue reports a character that people put right before a mention, such as a bracket, a quote or emphasis, or a letter
// of a script that has no spaces between words.
func mayGlue(before rune) bool {
	return before >= utf8.RuneSelf || bytes.IndexByte([]byte("([{<>\"'*_~|,;:"), byte(before)) >= 0
}

// quoted reads a path in double quotes, which may hold spaces and lines.
func (s *mentionScan) quoted(at int) (mentionToken, bool) {
	from := at + 2
	if from > len(s.text) || s.text[at+1] != '"' {
		return mentionToken{}, false
	}
	s.quotes.moveTo(from)
	end := s.quotes.after
	if end == len(s.text) {
		return mentionToken{}, false
	}
	token := newMentionToken(at, end+1, jstext.Trim(withoutFragment(s.text[from:end])))
	token.isQuoted = true
	return token, true
}

// glued reads a path in double quotes, or one that ends at white space or at a mark that few paths hold.
func (s *mentionScan) glued(at int) (mentionToken, bool) {
	if token, found := s.quoted(at); found {
		token.isGlued = true
		return token, true
	}
	path := leadingPath(s.text[at+1 : min(len(s.text), at+1+maxImportTargetBytes)])
	token := newMentionToken(at, at+1+len(path), path)
	token.isGlued = true
	return token, s.charge(len(path)) && len(path) > 0
}
