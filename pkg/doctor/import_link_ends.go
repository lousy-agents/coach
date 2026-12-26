package doctor

// linkEnd returns where the link whose text runs from opener to the ] at at ends, or 0 when the brackets make none.
func (s *inlineScan) linkEnd(opener inlineBracket, at int) int {
	after := at + 1
	if after < len(s.text) && s.text[after] == '(' {
		tail := linkTail{text: s.text, spans: &s.spans, at: after + 1}
		read := tail.parse()
		s.charge(tail.at - at)
		if read {
			return tail.at
		}
	}
	if len(s.labels) == 0 {
		return 0
	}
	if length := linkLabelLength(s.text[after:]); length > 0 {
		s.charge(length)
		if s.labels[labelKey(s.text[after+1:after+length-1])] {
			return after + length
		}
		return 0
	}
	return s.shortLinkEnd(opener, at)
}

// shortLinkEnd is linkEnd for [label] and [label][], whose text is the label.
func (s *inlineScan) shortLinkEnd(opener inlineBracket, at int) int {
	start := opener.at + 1
	if opener.image {
		start++
	}
	if opener.bracketAfter || at-start > maxLinkLabelBytes {
		return 0
	}
	s.charge(at - start)
	if !s.labels[labelKey(s.text[start:at])] {
		return 0
	}
	if at+2 < len(s.text) && string(s.text[at+1:at+3]) == "[]" {
		return at + 3
	}
	return at + 1
}
