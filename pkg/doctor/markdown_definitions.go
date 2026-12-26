package doctor

// takeDefinitions adds the labels of the link definitions a paragraph's text starts with, and returns where the rest of
// it starts.
func (l linkLabels) takeDefinitions(text []byte, charge func(int) bool) int {
	spans := codeSpans{text: text, charge: charge}
	at := 0
	for at < len(text) {
		label := linkLabelLength(text[at:])
		if label == 0 || at+label >= len(text) || text[at+label] != ':' {
			break
		}
		end := definitionEnd(linkTail{text: text, spans: &spans, at: at + label + 1})
		if end < 0 || !charge(end-at) {
			break
		}
		l[labelKey(text[at+1:at+label-1])] = true
		at = end
	}
	return at
}

// definitionEnd reads what follows a definition's colon, an address and an optional title with nothing after them on the
// line, and returns where the next line starts, or -1.
func definitionEnd(tail linkTail) int {
	if !tail.space() || !tail.target() || tail.targetEnd == tail.targetStart && tail.text[tail.at-1] != '>' {
		return -1
	}
	withoutTitle := nextLineAfterBlank(tail.text, tail.at)
	afterTarget := tail.at
	if tail.space() && tail.at > afterTarget && tail.startsTitle() && tail.quotedTitle() {
		if end := nextLineAfterBlank(tail.text, tail.at); end >= 0 {
			return end
		}
	}
	return withoutTitle
}

// nextLineAfterBlank returns where the line after at's starts when nothing but spaces and tabs is left on at's, or -1.
func nextLineAfterBlank(text []byte, at int) int {
	for at < len(text) && isSpaceOrTab(text[at]) {
		at++
	}
	switch {
	case at == len(text):
		return at
	case text[at] == '\n':
		return at + 1
	}
	return -1
}
