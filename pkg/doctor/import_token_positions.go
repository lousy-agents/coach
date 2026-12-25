package doctor

// insideCode reports whether offset lies inside a fenced block or a code span. Offsets come in increasing order, so
// the cursor over the regions moves forward only.
func (s *tokenScan) insideCode(offset int) bool {
	for s.region < len(s.code) && s.code[s.region].end <= offset {
		s.region++
	}
	return s.region < len(s.code) && s.code[s.region].start <= offset
}
