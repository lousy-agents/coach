package doctor

// htmlTagLength returns the length of the start or end tag that text, which starts with a <, starts with, by CommonMark
// 0.31's grammar, or 0. An end tag's name may hold colons, as Claude Code reads one.
func htmlTagLength(text []byte) int {
	name := tagNameAt(text)
	if len(name) == 0 {
		return 0
	}
	tag := htmlTag{text: text, at: 1 + len(name)}
	if text[1] == '/' {
		tag.at++
		for tag.take(':') {
			tag.at += tagNameLength(text[tag.at:])
		}
		tag.space()
	} else {
		if !tag.attributes() {
			return 0
		}
		tag.take('/')
	}
	if !tag.take('>') {
		return 0
	}
	return tag.at
}

// htmlTag reads a start tag's attributes. at moves past what it has read.
type htmlTag struct {
	text []byte
	at   int
}

func (t *htmlTag) take(c byte) bool {
	if t.at >= len(t.text) || t.text[t.at] != c {
		return false
	}
	t.at++
	return true
}

func (t *htmlTag) space() bool {
	start := t.at
	for t.at < len(t.text) && isTagSpace(t.text[t.at]) {
		t.at++
	}
	return t.at > start
}

func isTagSpace(c byte) bool {
	return isSpaceOrTab(c) || c == '\n' || c == '\r' || c == '\f' || c == '\v'
}
