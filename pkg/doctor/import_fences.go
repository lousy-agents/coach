package doctor

import "bytes"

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
		run := line.start + fenceIndent(text[line.start:line.end])
		if length := fenceRunLength(text[run:line.end]); length >= minFenceLength {
			lines = append(lines, fenceLine{start: start, length: length, char: text[run]})
			closers.addIfClosing(text, line, run, length)
		}
		start = line.next
	}
	return lines, closers, true
}

// fenceIndent returns how many spaces open line, up to maxLineStartIndent.
func fenceIndent(line []byte) int {
	indent := 0
	for indent < len(line) && indent < maxLineStartIndent && line[indent] == ' ' {
		indent++
	}
	return indent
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

// addIfClosing indexes line, whose fence run of length starts at run, when nothing but spaces and tabs follows the run,
// so it can close a fence.
func (f fenceClosers) addIfClosing(text []byte, line textLine, run, length int) {
	if isOnlySpacesAndTabs(text[run+length : line.end]) {
		f.add(closingKey{char: text[run], length: length}, line.start, line.end)
	}
}
