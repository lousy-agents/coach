package doctor

import "bytes"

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
