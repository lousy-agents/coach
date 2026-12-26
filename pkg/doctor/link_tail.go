package doctor

// linkTail reads what follows a link's text: its target, an optional title and the closing parenthesis. at moves past
// what it has read, and counted is how far that is counted as work.
type linkTail struct {
	text                   []byte
	spans                  *codeSpans
	start, at, counted     int
	targetStart, targetEnd int
}

func newLinkTail(text []byte, spans *codeSpans, at int) linkTail {
	return linkTail{text: text, spans: spans, start: at, at: at, counted: at}
}

// count counts what was read since it last did, once that is enough. It reports false when the scan must stop.
func (t *linkTail) count() bool {
	return t.at-t.counted < bytesPerPiece || t.countRest()
}

func (t *linkTail) countRest() bool {
	read := t.at - t.counted
	t.counted = t.at
	return t.spans == nil || t.spans.charge(read)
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
		if lines > 1 || !t.count() {
			return false
		}
	}
	return true
}
