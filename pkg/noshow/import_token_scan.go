package noshow

import (
	"bytes"
	"github.com/lousy-agents/coach/pkg/noshow/internal/jstext"
	"unicode/utf8"
)

// tokenSpan is a token found in a passage's text: the path that starts right after its @ runs to end. toEnd is where it
// would end if a backslash did not end it, and hidden is importToken's.
type tokenSpan struct {
	start, end, toEnd int
	hidden            bool
	readIn            itemReading
	isGlued           bool
}

// itemReading is which of the two readings of a list item's text a token is found in.
type itemReading int8

const (
	wholeReading itemReading = iota
	plainReading
)

func (s tokenSpan) inPlainTextOnly() tokenSpan {
	s.readIn = plainReading
	return s
}

// passageTokens finds the tokens in a passage's text, at most limit of them. cuts, in the order they start in, are the
// parts of it that are no plain text. glued, which limit does not count, holds what would be tokens but for the character
// right before the @, when withGlued asks for them.
type passageTokens struct {
	text   []byte
	charge func(int) bool
	cuts   []inlineCut
	words  importWords
	limit  int
	found  []tokenSpan

	withGlued bool
	glued     []tokenSpan
}

func newPassageTokens(text []byte, cuts []inlineCut, limit int, charge func(int) bool) passageTokens {
	return passageTokens{
		text: text, charge: charge, cuts: cuts, limit: limit, words: importWords{text: text, charge: charge, cuts: cuts},
	}
}

// find returns the tokens in each stretch of plain text from from on.
func (p *passageTokens) find(from int) []tokenSpan {
	for _, cut := range p.cuts {
		if cut.isEmpty() {
			continue
		}
		if !p.findIn(from, cut.start) {
			return p.found
		}
		from = max(from, cut.end)
	}
	p.findIn(from, len(p.text))
	return p.found
}

// findIn finds the tokens in text[from:to], a stretch of text of its own: an @ at its start or after white space, then a
// path, which runs to the next white space or backslash, though a backslash and a space are part of it. It returns false
// when the search is to stop.
func (p *passageTokens) findIn(from, to int) bool {
	taken := from
	for at := from; at < to; {
		start := bytes.IndexByte(p.text[at:to], '@') + at
		if start < at {
			return p.charge(to - at + markWork)
		}
		switch before := p.text[from:start]; {
		case start >= taken && startsToken(before):
			taken = p.take(start, to)
		case p.withGlued && mayGlueImport(before, start < taken):
			p.takeGlued(start, to)
		}
		if len(p.found) == p.limit || !p.charge(start+1-at) {
			return false
		}
		at = start + 1
	}
	return p.charge(markWork)
}

// take keeps the token whose @ is at start, when a path follows it, and returns where the search goes on.
func (p *passageTokens) take(start, to int) int {
	end := pathEnd(p.text[:to], start+1)
	if !startsPath(p.text[start+1 : end]) {
		return max(end, start+1)
	}
	span := tokenSpan{start: start, end: end, toEnd: end}
	if end < len(p.text) && p.text[end] == '\\' {
		span.toEnd = p.words.endAfter(end)
	}
	p.found = append(p.found, span)
	return end
}

// startsToken reports whether an @ right after before starts a token.
func startsToken(before []byte) bool {
	last, size := utf8.DecodeLastRune(before)
	return size == 0 || jstext.IsSpace(last)
}
