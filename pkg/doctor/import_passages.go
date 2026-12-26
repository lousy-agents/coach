package doctor

import (
	"math"
	"slices"
)

// readPassage adds the tokens of one passage in the order Claude Code reads them in: those it finds in the whole text of
// a list item before those only the plain text holds.
func (s *importScan) readPassage(passage importPassage) {
	prose := passage.prose(s.text)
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
		if !span.hidden && s.mentions == s.maxTokens {
			s.found.leftOut = true
			return
		}
		s.add(prose, span)
	}
}

// tokensRead returns the tokens Claude Code finds in a passage, sorted by where they start. It reads the plain text, the
// whole text of a list item's paragraph too, and nothing but the whole text of what follows a comment. A token only the
// whole text holds is hidden. At most one token more than the file may still hold is not hidden.
func (s *importScan) tokensRead(text []byte, passage importPassage, cuts []inlineCut) []tokenSpan {
	search := newPassageTokens(text, cuts, s.maxTokens-s.mentions+1, s.charge)
	plain := search.find(passage.from)
	if passage.kind != itemParagraph && passage.kind != afterComment {
		return plain
	}
	search = newPassageTokens(text, nil, math.MaxInt, s.charge)
	return mergedTokens(search.find(passage.from), plain, passage.kind == itemParagraph)
}

// mergedTokens returns whole, the tokens of a passage's whole text, with those that are not among plain hidden, and with
// withPlain the rest of plain too, all sorted by where they start.
func mergedTokens(whole, plain []tokenSpan, withPlain bool) []tokenSpan {
	merged := make([]tokenSpan, 0, len(whole)+len(plain))
	plainOnly := []tokenSpan{}
	for _, span := range whole {
		for len(plain) > 0 && plain[0].start < span.start {
			plainOnly, plain = append(plainOnly, plain[0].inPlainTextOnly()), plain[1:]
		}
		span.hidden = len(plain) == 0 || plain[0].start != span.start || plain[0].end != span.end
		if !span.hidden {
			span, plain = plain[0], plain[1:]
		}
		merged = append(merged, span)
	}
	if !withPlain {
		return merged
	}
	for _, span := range plain {
		plainOnly = append(plainOnly, span.inPlainTextOnly())
	}
	merged = append(merged, plainOnly...)
	slices.SortStableFunc(merged, func(a, b tokenSpan) int { return a.start - b.start })
	return merged
}

func byReading(a, b importToken) int { return int(a.readIn) - int(b.readIn) }
