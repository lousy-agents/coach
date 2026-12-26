package doctor

// openersBefore is what is known of the marks before a closer: from the one numbered checked back, none that is not
// skipped can open what it closes, and skipped is the first that is skipped and can, or -1.
type openersBefore struct{ checked, skipped int }

// openerSearch finds what opens the emphasis a closer ends, among the marks from the one numbered first on. It keeps what
// it learned for the closers that share an answer, so it looks at each mark a few times at most.
type openerSearch struct {
	*emphasis
	first int
	known map[openerKey]openersBefore
}

// openerFor returns the last mark before the one numbered closer that can open what it closes, or -1. One that is skipped
// opens only what no other can, and then the first of them does.
func (s *openerSearch) openerFor(closer int) int {
	mark := s.marks[closer]
	known, found := s.known[mark.openerKey()]
	if !found {
		known = openersBefore{checked: s.first - 1, skipped: -1}
	}
	skipped := -1
	for at := mark.previous; at > known.checked && s.charge(1); at = s.marks[at].previous {
		if !s.marks[at].opensFor(mark) {
			continue
		}
		if !s.marks[at].skipped {
			return at
		}
		skipped = at
	}
	if known.skipped < 0 {
		known.skipped = skipped
	}
	known.checked = mark.previous
	s.known[mark.openerKey()] = known
	return known.skipped
}

// forgetBetween forgets the skipped openers a pair dropped: those after opener and before next, and opener when none of
// its marks are left.
func (s *openerSearch) forgetBetween(opener, next int) {
	for key, known := range s.known {
		if known.skipped > opener && known.skipped < next || known.skipped == opener && s.marks[opener].length == 0 {
			known.skipped = -1
			s.known[key] = known
		}
	}
}
