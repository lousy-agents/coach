package doctor

// importWords finds where the words of a passage's text end, for paths that a backslash ends early. It is asked about
// places in the order they stand in, and reads each byte and each cut once, however many paths one word holds.
type importWords struct {
	text   []byte
	charge func(int) bool
	// cuts are those not yet passed, and spaceAt is where the last word looked at ends when no cut ends it first.
	cuts    []inlineCut
	spaceAt int
}

// endAfter returns where a token whose path ends at the backslash at at would end without it: at the next white space
// with no backslash before it, or the next cut that is no escape.
func (w *importWords) endAfter(at int) int {
	if at >= w.spaceAt {
		w.spaceAt = at
		for w.spaceAt < len(w.text) && w.text[w.spaceAt] == '\\' {
			w.spaceAt = pathEnd(w.text, w.spaceAt+1)
		}
		w.charge(w.spaceAt - at)
	}
	for len(w.cuts) > 0 && (w.cuts[0].start < at || w.cuts[0].escape || w.cuts[0].isEmpty()) {
		w.cuts = w.cuts[1:]
	}
	if len(w.cuts) == 0 {
		return w.spaceAt
	}
	return min(w.spaceAt, w.cuts[0].start)
}
