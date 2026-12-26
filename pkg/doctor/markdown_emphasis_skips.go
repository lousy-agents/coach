package doctor

import "bytes"

// byteRange is the stretch text[start:end] of a text.
type byteRange struct{ start, end int }

// emphasisSkips finds the stretches of a paragraph that Claude Code looks past when it looks for the marks that close
// emphasis: what stands between a < and the next >, between two backticks, and in [text](address), whether or not
// Markdown reads it as a tag, code or a link. So nothing is bold in "a < b **c** > d".
type emphasisSkips struct {
	text   []byte
	charge func(int) bool
}

// findEmphasisSkips returns the stretches of text, in order. Each kind of stretch is read from its first mark only up
// to the next such mark, so a text costs no more than a few times its length.
func findEmphasisSkips(text []byte, labels linkLabels, charge func(int) bool) []byteRange {
	skips := emphasisSkips{text: withoutReferences(text, labels, charge), charge: charge}
	found := []byteRange{}
	for at := 0; at < len(text); {
		end := skips.endOf(at)
		if end > at {
			found = append(found, byteRange{at, end})
		}
		next := max(end, at+1)
		if !charge(next - at) {
			break
		}
		at = next
	}
	return found
}

// skip marks the runs from the one numbered first on that are in one of the emphasisSkips of text[start:end], the text
// that holds them.
func (e *emphasis) skip(first int, text []byte, start, end int, labels linkLabels) {
	runs := e.marks[first:]
	if len(runs) < 2 {
		return
	}
	skips := findEmphasisSkips(text[start:end], labels, e.charge)
	for i := range runs {
		at := (*e.cuts)[runs[i].cut].start - start
		for len(skips) > 0 && skips[0].end <= at {
			skips = skips[1:]
		}
		runs[i].skipped = len(skips) > 0 && skips[0].start <= at
	}
}

// endOf returns where the stretch that starts at at ends, or 0 when none does.
func (s *emphasisSkips) endOf(at int) int {
	switch s.text[at] {
	case '<':
		return s.endAtMark(at, '>', "<>")
	case '`':
		return s.endAtMark(at, '`', "`")
	case '[':
		if end := s.endAtMark(at, ']', "[]"); end > 0 && end < len(s.text) && s.text[end] == '(' {
			return s.endOfParentheses(end)
		}
	}
	return 0
}

// endAtMark returns the end of the first of marks after at, if that is mark, or 0.
func (s *emphasisSkips) endAtMark(at int, mark byte, marks string) int {
	length := bytes.IndexAny(s.text[at+1:], marks)
	s.charge(max(length, 0))
	if length < 0 || s.text[at+1+length] != mark {
		return 0
	}
	return at + length + 2
}
