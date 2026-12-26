package doctor

// emphasisMark is a run of * or _ that may open or close emphasis: length of its marks are still unused, of size in
// all. cut is the place kept for the marks it closes with among the cuts, and the next one is for those it opens with.
// skipped marks a run in one of the emphasisSkips, which closes nothing.
type emphasisMark struct {
	length, size   int
	char           byte
	opens, closes  bool
	skipped        bool
	previous, next int
	cut            int
}

// emphasis finds the marks of a paragraph that make emphasis, by CommonMark 0.31's algorithm but for the runs Claude Code
// skips, and notes them in cuts. A
// run closes with its first marks and opens with its last, so it keeps an empty cut at either end.
type emphasis struct {
	marks  []emphasisMark
	cuts   *[]inlineCut
	charge func(int) bool
}

// add notes the run of marks text holds at at, and returns its length.
func (e *emphasis) add(text []byte, at int) int {
	mark := newEmphasisMark(text, at)
	last := len(e.marks)
	mark.previous, mark.next, mark.cut = last-1, last+1, len(*e.cuts)
	*e.cuts = append(*e.cuts, inlineCut{start: at, end: at}, inlineCut{start: at + mark.size, end: at + mark.size})
	e.marks = append(e.marks, mark)
	return mark.size
}

// openerKey tells apart the closers that cannot share an answer to "is there an opener further back".
type openerKey struct {
	char  byte
	opens bool
	size  int
}

func (m emphasisMark) openerKey() openerKey { return openerKey{m.char, m.opens, m.size % 3} }

// match matches the marks from the one numbered first on, and then forgets them, as a link's text keeps its emphasis to
// itself. It counts each mark it looks at, and returns false when charge does.
func (e *emphasis) match(first int) bool {
	search := openerSearch{emphasis: e, first: first, known: map[openerKey]openersBefore{}}
	for closer := first; closer < len(e.marks); {
		if !e.charge(markWork) {
			return false
		}
		mark := &e.marks[closer]
		if !mark.closes || mark.skipped {
			closer = mark.next
			continue
		}
		if opener := search.openerFor(closer); opener >= first {
			closer = e.pair(opener, closer)
			search.forgetBetween(opener, closer)
			continue
		}
		closer = mark.next
		if !mark.opens {
			e.drop(mark)
		}
	}
	e.marks = e.marks[:first]
	if first > 0 {
		e.marks[first-1].next = first
	}
	return true
}
