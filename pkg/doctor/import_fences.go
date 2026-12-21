package doctor

import "bytes"

// minFenceLength is the shortest run of backticks or tildes that opens a fenced block.
const minFenceLength = 3

// fenceLine is a line that starts with a run of three or more backticks or tildes.
type fenceLine struct {
	start, length int
}

// findFencedRegions finds the fenced blocks. A fence opens at a line that starts with three or more backticks or
// tildes and ends with a line end, and is closed by the first later line that is a run of the same character of exactly
// its length, with only spaces and tabs after it; when no such line follows, shorter runs are tried in turn, down to
// three. A fence that never closes hides nothing.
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
		if end, found := fenceEnd(text, line, closers); found {
			regions = append(regions, codeRegion{start: line.start, end: end})
			scanFrom = end
		}
	}
	return regions, true
}

// fenceEnd returns where the fence that line opens ends, and false when line opens none: it is the last line, with no
// line end, or no later line closes it.
func fenceEnd(text []byte, line fenceLine, closers fenceClosers) (int, bool) {
	opening := lineAt(text, line.start)
	if opening.next == len(text) && opening.end == len(text) {
		return 0, false
	}
	return closingEnd(closers, text[line.start], line.length, opening.next)
}

// collectFenceLines reads every line once and returns those that start with a fence run, and the ones among them
// that are only a run and trailing spaces or tabs, which can close a fence, indexed by character and length.
func collectFenceLines(text []byte, charge func(int) bool) ([]fenceLine, fenceClosers, bool) {
	lines := []fenceLine{}
	closers := fenceClosers{}
	for start := 0; start < len(text); {
		line := lineAt(text, start)
		if !charge(line.next - start) {
			return nil, nil, false
		}
		if length := fenceRunLength(text[line.start:line.end]); length >= minFenceLength {
			lines = append(lines, fenceLine{start: start, length: length})
			closers.addIfClosing(text, line, length)
		}
		start = line.next
	}
	return lines, closers, true
}

func fenceRunLength(line []byte) int {
	if len(line) == 0 || (line[0] != '`' && line[0] != '~') {
		return 0
	}
	length := 1
	for length < len(line) && line[length] == line[0] {
		length++
	}
	return length
}

func isOnlySpacesAndTabs(text []byte) bool {
	return len(bytes.Trim(text, " \t")) == 0
}

// addIfClosing indexes line, which starts with a fence run of length, when nothing but spaces and tabs follows the run,
// so it can close a fence.
func (f fenceClosers) addIfClosing(text []byte, line textLine, length int) {
	if isOnlySpacesAndTabs(text[line.start+length : line.end]) {
		f.add(closingKey{char: text[line.start], length: length}, line.start, line.end)
	}
}
