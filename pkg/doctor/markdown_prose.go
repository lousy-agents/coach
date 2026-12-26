package doctor

import (
	"bytes"
	"slices"
)

// proseLines is text[start:end] of a file: lines of one paragraph with only an LF between each and the next.
type proseLines struct {
	start, end int
}

// withLine adds the text of line to a paragraph's lines, joining it to the last of them when nothing else stands
// between, so a paragraph at the margin is one stretch of the file however many lines it has.
func withLine(lines []proseLines, line markdownLine) []proseLines {
	if last := len(lines) - 1; last >= 0 && lines[last].end+1 == line.ink {
		return append(lines[:last], proseLines{start: lines[last].start, end: line.end})
	}
	return append(lines, proseLines{start: line.ink, end: line.end})
}

// markdownProse is the text of one paragraph or heading, without the marks and indentation of the list items and block
// quotes it is in, and with each line end written as LF.
type markdownProse struct {
	text []byte
	// places says where each stretch of text is in the file.
	places []prosePlace
}

// prosePlace says that what starts at in the prose starts at inFile in the file.
type prosePlace struct {
	at, inFile int
}

// newMarkdownProse returns the prose lines hold in text, with between where one ends and the next starts. It copies them only when something in the file stands between
// them, so what it makes is never larger than the file.
func newMarkdownProse(text []byte, lines []proseLines, between string) markdownProse {
	if len(lines) == 1 {
		return markdownProse{text: text[lines[0].start:lines[0].end], places: []prosePlace{{inFile: lines[0].start}}}
	}
	prose := markdownProse{places: make([]prosePlace, 0, len(lines))}
	for _, line := range lines {
		if len(prose.places) > 0 {
			prose.text = append(prose.text, between...)
		}
		prose.places = append(prose.places, prosePlace{at: len(prose.text), inFile: line.start})
		prose.text = append(prose.text, text[line.start:line.end]...)
	}
	return prose
}

// inFile returns where the byte at in the prose is in the file.
func (p markdownProse) inFile(at int) int {
	next, _ := slices.BinarySearchFunc(p.places, at, func(place prosePlace, at int) int {
		if place.at <= at {
			return -1
		}
		return 1
	})
	place := p.places[next-1]
	return place.inFile + at - place.at
}

// mayHoldLink reports text with a ] right before a (, as every inline link has.
func mayHoldLink(text []byte) bool { return bytes.Contains(text, []byte("](")) }
