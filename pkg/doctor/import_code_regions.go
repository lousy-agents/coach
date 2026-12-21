package doctor

// codeRegion is text[start:end] of a fenced block or a code span, where nothing is an import.
type codeRegion struct {
	start, end int
}

// findCodeRegions returns the fenced blocks and code spans of text in text order, as Claude Code's import grammar
// finds them (docs/doctor/spec.md, "Imports"); they never overlap. It calls charge with the bytes it reads, and stops
// when charge returns false.
func findCodeRegions(text []byte, charge func(int) bool) ([]codeRegion, bool) {
	fences, ok := findFencedRegions(text, charge)
	if !ok {
		return nil, false
	}
	spans, ok := findCodeSpans(text, fences, charge)
	if !ok {
		return nil, false
	}
	return mergeRegions(fences, spans), true
}

// mergeRegions merges two lists that are each in text order into one.
func mergeRegions(first, second []codeRegion) []codeRegion {
	merged := make([]codeRegion, 0, len(first)+len(second))
	a, b := 0, 0
	for a < len(first) || b < len(second) {
		if b == len(second) || (a < len(first) && first[a].start <= second[b].start) {
			merged = append(merged, first[a])
			a++
			continue
		}
		merged = append(merged, second[b])
		b++
	}
	return merged
}
