package doctor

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
		return line.isBlank() || titleClosing(line.rest()[0]) == 0
	case wholeDefinition:
		return true
	}
	return false
}

// takes reports a line that makes the paragraph a whole definition, whatever block it would start elsewhere.
func (d *definitionLines) takes(line markdownLine) bool {
	text := line.definitionText()
	switch {
	case line.isBlank():
		return false
	case d.state == beforeTarget:
		end, _ := readDefinition(text, 0)
		return end == len(text)
	case d.state == inTitle:
		length, closed := titleLength(text, d.closing)
		return closed && nextLineAt(text, afterSpaces(text, length)) == len(text)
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
		if length, closed := titleLength(line, d.closing); !closed && length == len(line) {
			return
		}
	}
	*d = definitionLinesIn(prose())
}

// definitionLinesIn reads the whole text of a paragraph as far as it has come.
func definitionLinesIn(text []byte) definitionLines {
	label := linkLabelLength(text)
	switch {
	case label == 0 && len(text) > 0 && text[0] == '[' && !holdsBracket(text[1:]):
		return definitionLines{state: inLabel}
	case label == 0 || label == len(text) || text[label] != ':':
		return definitionLines{}
	}
	_, soFar := readDefinition(text, label+1)
	return soFar
}
