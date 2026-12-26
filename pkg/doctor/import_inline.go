package doctor

// inlineCut is a stretch of a paragraph, text[start:end], that is no plain text to Markdown. escape marks a backslash
// and the punctuation it escapes. One that is empty cuts nothing: it is the place of a mark that turned out to be text.
type inlineCut struct {
	start, end int
	escape     bool
}

func (c inlineCut) isEmpty() bool { return c.start == c.end }

// inlineBracket is a [ that may open a link's text, or, with image, the ![ of an image. cut is the place kept for it
// among the cuts, marks is how many emphasis marks came before it, and bracketAfter is set once another opens inside it.
type inlineBracket struct {
	at, cut, marks      int
	image, bracketAfter bool
}

// inlineScan finds the parts of one paragraph that are no plain text, in one pass from left to right, by CommonMark
// 0.31's inline grammar without GitHub's extensions, as Claude Code reads one: code spans, tags and other HTML, <address>
// links, escapes, images, and the marks of links and of emphasis.
type inlineScan struct {
	text     []byte
	charge   func(int) bool
	labels   linkLabels
	spans    codeSpans
	html     inlineHTML
	emphasis emphasis
	brackets []inlineBracket
	// inactiveBelow is how many of brackets, from the first, lie outside a link already found, which can hold no link.
	inactiveBelow int
	// cuts are in the order they start in. A mark that may turn out to be a cut keeps an empty place among them as it is
	// met, so they need no sorting.
	cuts []inlineCut
}

// findInlineCuts returns the cuts of text[from:], in the order they start in, and false when charge, which it calls with the bytes it
// reads, returned false.
func findInlineCuts(text []byte, from int, labels linkLabels, charge func(int) bool) ([]inlineCut, bool) {
	brackets, runs := countMarks(text[from:])
	scan := &inlineScan{
		text: text, charge: charge, labels: labels, spans: codeSpans{text: text, charge: charge},
		brackets: make([]inlineBracket, 0, brackets), cuts: make([]inlineCut, 0, brackets+2*runs),
	}
	scan.html = inlineHTML{text: text, charge: charge, missing: map[string]bool{}}
	scan.emphasis = emphasis{marks: make([]emphasisMark, 0, runs), cuts: &scan.cuts, charge: charge}
	for at := from; at < len(text); {
		kept := len(scan.cuts)
		next := scan.step(at)
		if !charge(next - at + markWork*(len(scan.cuts)-kept)) {
			return nil, false
		}
		at = next
	}
	scan.emphasis.skip(0, text, from, len(text), labels)
	return scan.cuts, scan.emphasis.match(0)
}

func (s *inlineScan) cut(start, end int) { s.cuts = append(s.cuts, inlineCut{start: start, end: end}) }

// step reads what is at at, and returns where the scan goes on.
func (s *inlineScan) step(at int) int {
	switch s.text[at] {
	case '\\':
		length := escapedLength(s.text, at)
		if length > 1 {
			s.cuts = append(s.cuts, inlineCut{start: at, end: at + length, escape: true})
		}
		return at + length
	case '`':
		end, isCode := s.spans.endOf(at)
		if isCode {
			s.cut(at, end)
		}
		return end
	case '<':
		length := s.html.lengthAt(at)
		if length > 0 {
			s.cut(at, at+length)
		}
		return at + max(length, 1)
	case '*', '_':
		return at + s.emphasis.add(s.text, at)
	case '!':
		if at+1 < len(s.text) && s.text[at+1] == '[' {
			s.open(inlineBracket{at: at, image: true})
			return at + 2
		}
	case '[':
		s.open(inlineBracket{at: at})
	case ']':
		return s.close(at)
	}
	return at + 1
}
