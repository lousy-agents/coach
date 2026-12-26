// Package claudefront reads a file's frontmatter as Claude Code 2.1.358 does, observed on 2026-12-26
// (docs/doctor/frontmatter-readers.md).
package claudefront

import (
	"bytes"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// Block is where a file's frontmatter stands in its text.
type Block struct {
	// Start and End bound what stands between the lines of dashes.
	Start, End int
	// Body is where the rest of the file starts, past the white space that follows the closing dashes.
	Body int
}

const dashes = "---"

// Find returns the frontmatter at the start of text, which holds no byte-order mark, and false when there is none. It opens
// with three dashes and white space up to a line's end, and closes at the next three dashes, wherever they stand.
func Find(text []byte) (Block, bool) {
	if !bytes.HasPrefix(text, []byte(dashes)) {
		return Block{}, false
	}
	space := text[len(dashes):jstext.SpaceEnd(text, len(dashes))]
	newline := bytes.LastIndexByte(space, '\n')
	if newline < 0 {
		return Block{}, false
	}
	start := len(dashes) + newline + 1
	length := bytes.Index(text[start:], []byte(dashes))
	if length < 0 {
		return Block{}, false
	}
	end := start + length
	return Block{Start: start, End: end, Body: jstext.SpaceEnd(text, end+len(dashes))}, true
}
