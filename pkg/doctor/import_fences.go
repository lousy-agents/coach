package doctor

// minFenceLength is the shortest run of backticks or tildes that opens a fenced block.
const minFenceLength = 3

// fenceLine is a line that starts, after at most maxLineStartIndent spaces, with a run of three or more backticks or
// tildes of char.
type fenceLine struct {
	start, length int
	char          byte
}

// findFencedRegions finds the fenced blocks. A fence opens at a line that starts, after at most three spaces, as
// CommonMark allows, with three or more backticks or tildes and ends with a line end, and is closed by the first later
// line that, after at most three spaces, is a run of the same character of exactly its length, with only spaces and
// tabs after it; when no such line follows, shorter runs are tried in turn, down to three. A fence that never closes
// hides nothing. Tokens start their line after the same indent (review round 1, M4).
func findFencedRegions(text []byte, charge func(int) bool) ([]codeRegion, bool) {
	lines, closers, ok := collectFenceLines(text, charge)
	if !ok {
		return nil, false
	}
	regions := []codeRegion{}
	scanFrom := 0
	for _, line := range lines {
		if line.start < scanFrom {
			continue
		}
		end, found, steps := fenceEnd(text, line, closers)
		if !charge(steps * readBytesPerCharge) {
			return nil, false
		}
		if found {
			regions = append(regions, codeRegion{start: line.start, end: end})
			scanFrom = end
		}
	}
	return regions, true
}

// fenceEnd returns where the fence that line opens ends, and false when line opens none: it is the last line, with no
// line end, or no later line closes it. It also returns the steps the search for a closer took.
func fenceEnd(text []byte, line fenceLine, closers fenceClosers) (int, bool, int) {
	opening := lineAt(text, line.start)
	if opening.next == len(text) && opening.end == len(text) {
		return 0, false, 0
	}
	return closingEnd(closers, line.char, line.length, opening.next)
}
