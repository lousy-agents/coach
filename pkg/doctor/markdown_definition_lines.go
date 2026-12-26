package doctor

import "bytes"

// openDefinition says how far the lines of an open paragraph have come as one link definition.
type openDefinition int8

const (
	// noDefinition is for text that starts with no definition, or that goes on after one.
	noDefinition openDefinition = iota
	beforeLabel
	inLabel
	beforeTarget
	// beforeTitle is a whole definition whose title may still follow on the next line, and wholeDefinition one that
	// nothing can add to.
	beforeTitle
	inTitle
	wholeDefinition
)

// definitionLines follows the open paragraph line by line as long as it is one link definition, since to Claude Code a
// definition is a block of its own: the line below it can start one that no paragraph lets a line start, such as
// <rules> alone or indented code. Only a few of a definition's lines have it read the paragraph again.
type definitionLines struct {
	state openDefinition
	// closing is what ends the title in inTitle.
	closing byte
}

// endsBefore reports a paragraph that is a whole definition, which line is no part of.
func (d *definitionLines) endsBefore(line markdownLine) bool {
	switch d.state {
	case beforeTitle:
		return line.isBlank() || bytes.IndexByte([]byte(`"'(`), line.rest()[0]) < 0
	case wholeDefinition:
		return true
	}
	return false
}

// add follows the paragraph through line, its last. prose returns the whole paragraph.
func (d *definitionLines) add(line []byte, prose func() []byte) {
	switch d.state {
	case noDefinition:
		return
	case inLabel:
		if !holdsBracket(line) {
			return
		}
	case inTitle:
		title := linkTail{text: line}
		if !title.endTitle(d.closing) && title.at == len(line) {
			return
		}
	}
	*d = definitionLinesIn(prose())
}
