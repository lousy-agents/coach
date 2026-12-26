package doctor

import "bytes"

// markdownLink is one inline link or image: text[start:end] runs from its [, or an image's !, to just past its closing
// parenthesis, and text[targetStart:targetEnd] is its target as written, without angle brackets.
type markdownLink struct {
	start, end             int
	targetStart, targetEnd int
}

// linkOpener is a [ that may open a link's text, or, with image, the ![ of an image.
type linkOpener struct {
	at    int
	image bool
}

// linkScan finds the inline links of one paragraph in one pass from left to right, by CommonMark's grammar
// (docs/doctor/spec.md, "References"), stepping over each code span and HTML comment it comes to.
type linkScan struct {
	text    []byte
	charge  func(int) bool
	spans   codeSpans
	openers []linkOpener
	// inactiveBelow is how many of openers, from the first, lie outside a link already found. A link holds no link, so
	// the ones that are not images close nothing.
	inactiveBelow int
	// commentsEnd is false once a comment opener had no closer after it, so no later one has either.
	commentsEnd bool
	// counted is how many bytes of the step under way are counted as work already.
	counted int
	found   []markdownLink
}

// findMarkdownLinks returns the inline links and images in text, a paragraph's, in the order their targets appear. It
// calls charge with the bytes it reads, and stops, returning what it has, when charge returns false.
func findMarkdownLinks(text []byte, charge func(int) bool) []markdownLink {
	scan := linkScan{text: text, charge: charge, spans: codeSpans{text: text, charge: charge}, commentsEnd: true}
	for at := 0; at < len(text); {
		scan.counted = 0
		next := scan.step(at)
		if !charge(next - at - scan.counted) {
			break
		}
		at = next
	}
	return scan.found
}

// step reads what is at at, and returns where the scan goes on.
func (s *linkScan) step(at int) int {
	switch s.text[at] {
	case '\\':
		return at + escapedLength(s.text, at)
	case '`':
		end, _ := s.spans.endOf(at)
		return end
	case '<':
		return s.comment(at)
	case '!':
		if at+1 < len(s.text) && s.text[at+1] == '[' {
			s.openers = append(s.openers, linkOpener{at: at, image: true})
			return at + 2
		}
	case '[':
		s.openers = append(s.openers, linkOpener{at: at})
	case ']':
		return s.close(at)
	}
	return at + 1
}

// comment steps over an HTML comment that starts at at. One that does not end in the paragraph is only text.
func (s *linkScan) comment(at int) int {
	if !s.commentsEnd || !bytes.HasPrefix(s.text[at:], commentOpening) {
		return at + 1
	}
	length := commentLength(s.text[at:])
	if length < 0 {
		s.commentsEnd = false
		s.charge(len(s.text) - at)
		return at + 1
	}
	return at + length
}

// close matches the ] at at with the last open bracket, and records a link when a target in parentheses follows it.
func (s *linkScan) close(at int) int {
	last := len(s.openers) - 1
	if last < 0 {
		return at + 1
	}
	opener := s.openers[last]
	active := opener.image || last >= s.inactiveBelow
	s.openers, s.inactiveBelow = s.openers[:last], min(s.inactiveBelow, last)
	if !active || at+1 >= len(s.text) || s.text[at+1] != '(' {
		return at + 1
	}
	tail := newLinkTail(s.text, &s.spans, at+2)
	read := tail.parse()
	tail.countRest()
	if !read {
		return at + 1
	}
	s.counted = tail.at - tail.start
	s.found = append(s.found, markdownLink{start: opener.at, end: tail.at, targetStart: tail.targetStart, targetEnd: tail.targetEnd})
	if !opener.image {
		s.inactiveBelow = last
	}
	return tail.at
}
