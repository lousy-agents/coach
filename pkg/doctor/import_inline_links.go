package doctor

func (s *inlineScan) open(bracket inlineBracket) {
	if last := len(s.brackets) - 1; last >= 0 {
		s.brackets[last].bracketAfter = true
	}
	bracket.marks, bracket.cut = len(s.emphasis.marks), len(s.cuts)
	s.cut(bracket.at, bracket.at)
	s.brackets = append(s.brackets, bracket)
}

// close matches the ] at at with the last open bracket, and cuts the marks of the link, or the whole image, they make.
func (s *inlineScan) close(at int) int {
	last := len(s.brackets) - 1
	if last < 0 {
		return at + 1
	}
	opener := s.brackets[last]
	active := opener.image || last >= s.inactiveBelow
	s.brackets, s.inactiveBelow = s.brackets[:last], min(s.inactiveBelow, last)
	if !active {
		return at + 1
	}
	end := s.linkEnd(opener, at)
	if end == 0 {
		return at + 1
	}
	if !opener.image {
		s.emphasis.skip(opener.marks, s.text, opener.at+1, at, s.labels)
	}
	s.emphasis.match(opener.marks)
	if opener.image {
		s.cuts[opener.cut].end = end
		return end
	}
	s.cuts[opener.cut].end = opener.at + 1
	s.cut(at, end)
	s.inactiveBelow = last
	return end
}
