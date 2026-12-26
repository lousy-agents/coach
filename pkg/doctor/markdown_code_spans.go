package doctor

import "slices"

// codeSpans finds the code spans of one paragraph: text between two runs of backticks of the same length.
type codeSpans struct {
	text   []byte
	charge func(int) bool
	// runs holds where each run of backticks starts, by its length, in order; it is built when the first backtick is
	// met.
	runs map[int][]int
}

// endOf returns where the code span that opens with the backtick at at ends, and false when no later run closes it. Then
// it returns the end of the opening run, which is only text.
func (s *codeSpans) endOf(at int) (int, bool) {
	if s.runs == nil {
		s.findRuns()
	}
	length := runLength(s.text[at:])
	starts := s.runs[length]
	next, _ := slices.BinarySearch(starts, at+length)
	if next == len(starts) {
		return at + length, false
	}
	return starts[next] + length, true
}

func (s *codeSpans) findRuns() {
	s.runs = map[int][]int{}
	for at := 0; at < len(s.text); {
		length := 1
		if s.text[at] == '`' {
			length = runLength(s.text[at:])
			s.runs[length] = append(s.runs[length], at)
		}
		if !s.charge(length) || s.text[at] == '`' && !s.charge(markWork) {
			return
		}
		at += length
	}
}
