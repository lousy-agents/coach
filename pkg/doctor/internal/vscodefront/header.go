// Package vscodefront reads the frontmatter of a GitHub Copilot instruction file as VS Code 1.151.0 does
// (docs/doctor/frontmatter-readers.md). VS Code reads a language of its own there, which looks like YAML: it knows no
// anchors, aliases, tags or merge keys, takes them for text, and never refuses a file.
package vscodefront

import (
	"bytes"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// Header is where a file's frontmatter stands in its text.
type Header struct {
	Start, End int
	// Body is where the line after the closing one starts.
	Body int
	// IsClosed is false when no line closes the frontmatter, which then goes on to the end of the file.
	IsClosed bool
}

// Find returns the frontmatter at the start of text, which holds no byte-order mark, and false when there is none. Its first
// line, and the line that closes it, hold three dashes and otherwise only white space.
func Find(text []byte, tick func() bool) (Header, bool) {
	first, start := cutLine(text, 0)
	if !isDashes(text[:first]) {
		return Header{}, false
	}
	for from := start; from < len(text); {
		end, next := cutLine(text, from)
		if !tickLine(tick, end-from) {
			break
		}
		if isDashes(text[from:end]) {
			return Header{Start: start, End: from, Body: next, IsClosed: true}, true
		}
		from = next
	}
	return Header{Start: start, End: len(text), Body: len(text)}, true
}

// tickLine calls tick for a line and for each workPerTick bytes of it, and returns false once tick does.
func tickLine(tick func() bool, length int) bool {
	for range 1 + length/workPerTick {
		if !tick() {
			return false
		}
	}
	return true
}

func isDashes(line []byte) bool {
	return bytes.HasPrefix(line, []byte("---")) && len(jstext.Trim(line[3:])) == 0
}

// cutLine returns where the line that starts at from ends and where the next one starts. A line ends at LF, at CR or at the
// two together.
func cutLine(text []byte, from int) (end, next int) {
	length := bytes.IndexAny(text[from:], "\r\n")
	if length < 0 {
		return len(text), len(text)
	}
	end = from + length
	return end, end + newlineLength(text[end:])
}

// newlineLength is how many bytes of the start of text end a line.
func newlineLength(text []byte) int {
	switch {
	case bytes.HasPrefix(text, []byte("\r\n")):
		return 2
	case len(text) > 0 && (text[0] == '\n' || text[0] == '\r'):
		return 1
	}
	return 0
}
