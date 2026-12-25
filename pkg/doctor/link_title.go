package doctor

// title reads a title in quotes or parentheses and the space after it, when one is there.
func (t *linkTail) title() bool {
	if t.at >= len(t.text) {
		return true
	}
	closing := t.text[t.at]
	switch closing {
	case '"', '\'':
	case '(':
		closing = ')'
	default:
		return true
	}
	for t.at++; t.at < len(t.text); t.at += escapedLength(t.text, t.at) {
		switch t.text[t.at] {
		case closing:
			t.at++
			return t.space()
		case '(':
			if closing == ')' {
				return false
			}
		}
	}
	return false
}
