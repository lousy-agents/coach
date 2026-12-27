package doctor

import (
	"math"
	"slices"
)

// readPassage adds the tokens of one passage in the order Claude Code reads them in: those it finds in the whole text of
// a list item before those only the plain text holds.
func (s *importScan) readPassage(passage importPassage) {
	prose := passage.prose(s.text)
	if passage.kind == htmlText {
		s.readHTMLBlock(prose)
		return
	}
	cuts, ok := findInlineCuts(prose.text, passage.from, s.labels, s.charge)
	if !ok {
		return
	}
	first := len(s.found.tokens)
	defer func() { slices.SortStableFunc(s.found.tokens[first:], byReading) }()
	for _, span := range s.tokensRead(prose.text, passage, cuts) {
		if !s.tick() {
			s.stopped = true
			return
		}
		if span.isGlued {
			s.addAside(EdgeGlued, prose, span)
			continue
		}
		if !span.hidden && s.mentions == s.maxTokens {
			s.found.leftOut = true
			return
		}
		s.add(prose, span)
	}
}

// tokensRead returns the tokens Claude Code finds in a passage, sorted by where they start. It reads the plain text, the
// whole text of a list item's paragraph too, and nothing but the whole text of what follows a comment. A token only the
// whole text holds is hidden. At most one token more than the file may still hold is not hidden. Those in the plain text
// that are glued are among them.
func (s *importScan) tokensRead(text []byte, passage importPassage, cuts []inlineCut) []tokenSpan {
	search := newPassageTokens(text, cuts, s.maxTokens-s.mentions+1, s.charge)
	search.withGlued = true
	plain := search.find(passage.from)
	found := plain
	if passage.kind == itemParagraph || passage.kind == afterComment {
		whole := newPassageTokens(text, nil, math.MaxInt, s.charge)
		found = mergedTokens(whole.find(passage.from), plain, passage.kind == itemParagraph)
	}
	return withGluedTokens(found, search.glued)
}
