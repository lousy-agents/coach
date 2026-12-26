package doctor

import "bytes"

// keyPlace is where a key is written: from its name, with a quote before it, to the end of its line.
type keyPlace struct{ start, end int }

// keyFinder looks for where keys are written in text[start:end], and calls tick at each place that may be one.
type keyFinder struct {
	text       []byte
	start, end int
	tick       func() bool
}

// first returns the first place where one of names is written as a key: first on its line, or after a brace, a comma, a dash
// or a question mark, and before a colon or, after a question mark, at the end of its line.
func (f keyFinder) first(names []string) (keyPlace, bool) {
	first, found := keyPlace{}, false
	for _, name := range names {
		if at, ok := f.find(name, isWrittenAsKey); ok && (!found || at.start < first.start) {
			first, found = at, true
		}
	}
	return first, found
}

// find returns the first place of name that accepts takes, given what stands before it and after it.
func (f keyFinder) find(name string, accepts func(before, after []byte) bool) (keyPlace, bool) {
	for from := f.start; f.tick(); {
		length := bytes.Index(f.text[from:f.end], []byte(name))
		if length < 0 {
			break
		}
		at := from + length
		from = at + len(name)
		if accepts(f.text[f.start:at], f.text[from:f.end]) {
			at = openingQuote(f.text, f.start, at)
			return keyPlace{start: at, end: at + len(lineText(f.text[at:f.end]))}, true
		}
	}
	return keyPlace{}, false
}

// positionOfFirst places the first of names that is written as a key, and nothing when none is.
func (f keyFinder) positionOfFirst(names []string) textPosition {
	at, found := f.first(names)
	if !found {
		return textPosition{}
	}
	return positionOf(f.text, at.start)
}

// openingQuote returns where the quote right before at stands, or at when there is none.
func openingQuote(text []byte, start, at int) int {
	if at > start && isQuote(text[at-1]) {
		return at - 1
	}
	return at
}

// lineText returns text up to the end of its first line, without the white space there.
func lineText(text []byte) []byte {
	if end := bytes.IndexAny(text, "\r\n"); end >= 0 {
		text = text[:end]
	}
	return bytes.TrimRight(text, " \t")
}

func isQuote(c byte) bool { return c == '"' || c == '\'' }

func isWrittenAsKey(before, after []byte) bool {
	if len(before) > 0 && isQuote(before[len(before)-1]) {
		before = before[:len(before)-1]
	}
	if len(after) > 0 && isQuote(after[0]) {
		after = after[1:]
	}
	before = bytes.TrimRight(before, " \t")
	isComplex := len(before) > 0 && before[len(before)-1] == '?'
	after = bytes.TrimLeft(after, " \t")
	endsLine := len(after) == 0 || after[0] == '\r' || after[0] == '\n'
	if !(isComplex && endsLine) && !(len(after) > 0 && after[0] == ':') {
		return false
	}
	before = bytes.TrimRight(before, " \t-?")
	return len(before) == 0 || bytes.IndexByte([]byte("\r\n{,"), before[len(before)-1]) >= 0
}

func isWrittenAnywhere([]byte, []byte) bool { return true }
