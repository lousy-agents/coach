package claudefront

import (
	"slices"

	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// rewritten is a block with quotes put around some of its values, and where each of its lines comes from.
type rewritten struct {
	text  []byte
	lines []rewrittenLine
	// hasMergeKey says that the block writes a merge key.
	hasMergeKey bool
}

// rewrittenLine is a line that starts at start in the new text and at from in the block.
type rewrittenLine struct {
	start, from int
	// tabs counts the tabs that opened the line, each of which became two spaces.
	tabs int
	// quote is where the opening quote put in stands in the new text, 0 when there is none, and value is what it opens,
	// in the block.
	quote int
	value yamlblock.Span
}

// original returns where the text at at stands in the block. A nil r changed nothing.
func (r *rewritten) original(at yamlblock.Span) yamlblock.Span {
	if r == nil {
		return at
	}
	line := r.lineOf(at.Start)
	if r.putQuotesAt(at) {
		return line.value
	}
	return yamlblock.Span{Start: line.offset(at.Start), End: r.lineOf(at.End).offset(at.End)}
}

// putQuotesAt reports whether the text at at stands in quotes that were put around it. A nil r put none.
func (r *rewritten) putQuotesAt(at yamlblock.Span) bool {
	if r == nil {
		return false
	}
	line := r.lineOf(at.Start)
	return line.quote > 0 && at.Start >= line.quote
}

func (r *rewritten) lineOf(offset int) rewrittenLine {
	at, found := slices.BinarySearchFunc(r.lines, offset, func(line rewrittenLine, offset int) int { return line.start - offset })
	if !found {
		at--
	}
	return r.lines[at]
}

func (l rewrittenLine) offset(at int) int {
	return l.from + at - l.start - l.tabs
}
