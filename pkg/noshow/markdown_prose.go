package noshow

import (
	"bytes"
	"slices"
)

// proseLines is text[start:end] of a file: lines of one paragraph with only an LF between each and the next.
type proseLines struct {
	start, end int
	// tabsAreSpaces is set for the lines of a list item below its first, in which Claude Code reads each tab as spaces.
	tabsAreSpaces bool
}

// withLine adds the text of line to a paragraph's lines, joining it to the last of them when nothing else stands
// between, so a paragraph at the margin is one stretch of the file however many lines it has.
func withLine(lines []proseLines, line markdownLine) []proseLines {
	if last := len(lines) - 1; last >= 0 && lines[last].end+1 == line.ink && lines[last].tabsAreSpaces == line.wideTabs {
		return append(lines[:last], proseLines{start: lines[last].start, end: line.end, tabsAreSpaces: line.wideTabs})
	}
	return append(lines, proseLines{start: line.ink, end: line.end, tabsAreSpaces: line.wideTabs})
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

// definitionText returns the text of lines as Claude Code reads link definitions in it. It copies only what stands on several
// stretches of the file or holds a tab.
func definitionText(text []byte, lines []proseLines) []byte {
	if len(lines) == 1 {
		return lines[0].definitionText(text)
	}
	prose := newMarkdownProse(text, lines, "\n")
	for i, line := range lines {
		copy(prose.text[prose.places[i].at:], line.definitionText(text))
	}
	return prose.text
}

// definitionText returns what p is of text, with a space for each tab where tabs are spaces.
func (p proseLines) definitionText(text []byte) []byte {
	if p.tabsAreSpaces {
		return withSpacesForTabs(text[p.start:p.end])
	}
	return text[p.start:p.end]
}

func withSpacesForTabs(text []byte) []byte {
	if bytes.IndexByte(text, '\t') < 0 {
		return text
	}
	return bytes.ReplaceAll(text, []byte("\t"), []byte(" "))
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
