package claudefront

import (
	"bytes"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// Part is what stands between two commas of a text that paths gives.
type Part struct {
	// Number counts the parts up to this one.
	Number int
	// Text is the part without the white space around it, and At where it is written in the block. At is the whole text's
	// place when that is written in another way than it reads, with an escape or over several lines.
	Text string
	At   yamlblock.Span
	// StartsText marks the first part of a text.
	StartsText bool
	// OpensList and ClosesList mark a part that holds the first or last bracket of a list, which became text with the rest of
	// the list.
	OpensList, ClosesList bool
	// MayHoldComment marks a part that nobody wrote in quotes, so that a # after white space in it was meant as a comment.
	MayHoldComment bool
}

// writtenText is a text that a key gives, and how it is written in the block.
type writtenText struct {
	text string
	at   yamlblock.Span
	// from is where the text starts in the block when it stands there as it reads, and -1 when it does not.
	from           int
	brackets       listBrackets
	mayHoldComment bool
}

// eachText yields each text that the key name gives.
func (k Keys) eachText(name string, yield func(text writtenText) bool) {
	value, found := k.mapping.Value(name)
	if !found {
		return
	}
	value.Strings(func(text string, at yamlblock.Span) bool {
		written := writtenText{text: text, at: k.written.original(at)}
		written.from = placeOf(text, k.block, written.at)
		if k.written.putQuotesAt(at) {
			written.mayHoldComment = true
			written.brackets = findListBrackets(text)
		} else {
			written.mayHoldComment = isBlockScalar(k.block[written.at.Start:])
		}
		return yield(written)
	})
}

// placeOf returns where text starts at at in block, past a quote that opens it, or -1 when at holds another text.
func placeOf(text string, block []byte, at yamlblock.Span) int {
	written := block[at.Start:at.End]
	if string(written) == text {
		return at.Start
	}
	if len(written) == len(text)+2 && isInQuotes(written) && string(written[1:len(written)-1]) == text {
		return at.Start + 1
	}
	return -1
}

func isBlockScalar(written []byte) bool {
	return bytes.HasPrefix(written, []byte("|")) || bytes.HasPrefix(written, []byte(">"))
}

// part returns the part of the text from start to end.
func (t writtenText) part(number, start, end int) Part {
	part := Part{Number: number, At: t.at, StartsText: start == 0, MayHoldComment: t.mayHoldComment, OpensList: t.brackets.openIn(start), ClosesList: t.brackets.closeIn(start, end)}
	left := strings.TrimLeftFunc(t.text[start:end], jstext.IsSpace)
	part.Text = trimmed(left)
	if t.from >= 0 {
		at := t.from + end - len(left)
		part.At = yamlblock.Span{Start: at, End: at + len(part.Text)}
	}
	return part
}
