package findingmatch

import "strings"

// Span is a range of lines, both ends included.
type Span struct{ Start, End int }

// Located gives the span that a span of the planted tree has in the tree that was reviewed, and false when the code
// is gone from that file.
type Located func(path string, planted Span) (Span, bool)

// Unchanged is for a review of the planted tree itself.
func Unchanged(_ string, planted Span) (Span, bool) { return planted, true }

// AfterEdits carries spans over from the planted files to the reviewed ones by comparing their lines. Both maps are
// keyed by the path relative to the repository's root. A site is gone when none of its lines is left and nothing was
// written in their place, or when its file is gone. Code that moved to another file or changed its place in the file
// counts as gone too.
func AfterEdits(planted, reviewed map[string][]byte) Located {
	carried := map[string]lineMap{}
	return func(path string, span Span) (Span, bool) {
		lines, done := carried[path]
		if !done {
			after, kept := reviewed[path]
			before, known := planted[path]
			if !kept || !known {
				return Span{}, false
			}
			lines = compareLines(splitLines(before), splitLines(after))
			carried[path] = lines
		}
		return lines.carry(span)
	}
}

func splitLines(content []byte) []string {
	return strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
}

// lineMap holds, for each line of the old file from 1, its line in the new file, or 0 when it was removed. The line
// before the first and the line after the last map to the same places in the new file.
type lineMap []int

func compareLines(old, new []string) lineMap {
	common := make([][]int, len(old)+1)
	for i := range common {
		common[i] = make([]int, len(new)+1)
	}
	for i := len(old) - 1; i >= 0; i-- {
		for j := len(new) - 1; j >= 0; j-- {
			if old[i] == new[j] {
				common[i][j] = common[i+1][j+1] + 1
			} else {
				common[i][j] = max(common[i+1][j], common[i][j+1])
			}
		}
	}
	lines := make(lineMap, len(old)+2)
	lines[len(old)+1] = len(new) + 1
	for i, j := 0, 0; i < len(old) && j < len(new); {
		switch {
		case old[i] == new[j]:
			lines[i+1] = j + 1
			i, j = i+1, j+1
		case common[i+1][j] >= common[i][j+1]:
			i++
		default:
			j++
		}
	}
	return lines
}

// carry widens a span whose first or last line was rewritten to everything written between the nearest lines that stayed.
func (m lineMap) carry(span Span) (Span, bool) {
	if span.Start < 1 || span.End >= len(m)-1 || span.Start > span.End {
		return Span{}, false
	}
	start, end := m[span.Start], m[span.End]
	if start == 0 {
		before := span.Start - 1
		for before > 0 && m[before] == 0 {
			before--
		}
		start = m[before] + 1
	}
	if end == 0 {
		after := span.End + 1
		for m[after] == 0 {
			after++
		}
		end = m[after] - 1
	}
	return Span{start, end}, start <= end
}
