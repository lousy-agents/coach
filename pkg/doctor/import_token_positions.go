package doctor

import (
	"bytes"
)

// positionOf returns the line and column of offset, counting the lines from where the last call left off.
func (s *tokenScan) positionOf(offset int) (int, int) {
	for {
		lf := bytes.IndexByte(s.text[s.countedTo:offset], '\n')
		if lf < 0 {
			break
		}
		s.line++
		s.lineStart = s.countedTo + lf + 1
		s.countedTo = s.lineStart
	}
	s.countedTo = offset
	return s.line, offset - s.lineStart + 1
}

// insideCode reports whether offset lies inside a fenced block or a code span. Offsets come in increasing order, so
// the cursor over the regions moves forward only.
func (s *tokenScan) insideCode(offset int) bool {
	for s.region < len(s.code) && s.code[s.region].end <= offset {
		s.region++
	}
	return s.region < len(s.code) && s.code[s.region].start <= offset
}
