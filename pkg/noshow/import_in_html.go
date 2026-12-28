package noshow

import "math"

// readHTMLBlock adds the tokens in an HTML block, where Claude Code reads no import, that would be some below a blank line, so
// not those in a comment or in code. It reads each part between those by itself, so that however many there are, it reads the
// block once.
func (s *importScan) readHTMLBlock(prose markdownProse) {
	parts := htmlParts{text: prose.text, charge: s.charge}
	for parts.next() && !s.stopped {
		if part := prose.text[parts.start:parts.end]; mayHoldImport(part) {
			s.readHTMLPart(prose, parts.start, part)
		}
	}
}

// readHTMLPart adds the tokens in part, which starts at start in the text of prose.
func (s *importScan) readHTMLPart(prose markdownProse, start int, part []byte) {
	cuts, ok := findInlineCuts(part, 0, s.labels, s.charge)
	if !ok {
		return
	}
	search := newPassageTokens(part, cuts, math.MaxInt, s.charge)
	search.withGlued = true
	found := search.find(0)
	for _, span := range withGluedTokens(found, search.glued) {
		if !s.tick() {
			s.stopped = true
			return
		}
		span.start, span.end = span.start+start, span.end+start
		s.addAside(EdgeInHTML, prose, span)
	}
}
