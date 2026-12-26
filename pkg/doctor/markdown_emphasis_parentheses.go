package doctor

// endOfParentheses returns where the parentheses that open at at close, or 0 when they don't or hold parentheses that
// hold others.
func (s *emphasisSkips) endOfParentheses(at int) int {
	depth := 0
	for end := at; end < len(s.text); end += escapedLength(s.text, end) {
		s.charge(1)
		switch s.text[end] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 {
			return end + 1
		}
		if depth > 2 {
			return 0
		}
	}
	return 0
}
