package doctor

// linkTail reads what follows a link's text: its target, an optional title and the closing parenthesis. at moves past
// what it has read.
type linkTail struct {
	text                   []byte
	spans                  *codeSpans
	at                     int
	targetStart, targetEnd int
}

// parse reads the tail that starts just past its opening parenthesis, and reports whether it is one.
func (t *linkTail) parse() bool {
	if !t.space() || !t.target() {
		return false
	}
	afterTarget := t.at
	if !t.space() {
		return false
	}
	if t.at > afterTarget && !t.title() {
		return false
	}
	return t.take(')')
}

// take steps over c, and reports whether it was there.
func (t *linkTail) take(c byte) bool {
	if t.at >= len(t.text) || t.text[t.at] != c {
		return false
	}
	t.at++
	return true
}

// space steps over spaces, tabs and at most one line end, and reports false at a second.
func (t *linkTail) space() bool {
	lines := 0
	for ; t.at < len(t.text); t.at++ {
		switch c := t.text[t.at]; {
		case isSpaceOrTab(c):
		case c == '\n':
			lines++
		default:
			return true
		}
		if lines > 1 {
			return false
		}
	}
	return true
}
