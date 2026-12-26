package vscodefront

import "bytes"

type tokenKind uint8

const (
	endOfText tokenKind = iota
	scalar
	colon
	dash
	comma
	mapStart
	mapEnd
	listStart
	listEnd
	newline
	indentation
	comment
	documentStart
	documentEnd
)

// token is a piece of the header. column is how far from the start of its line it stands.
type token struct {
	kind               tokenKind
	isPlain            bool
	start, end, column int
	// text is what a scalar says.
	text []byte
}

// isSpace reports a token that says nothing: a line's end, its indentation or a comment.
func (t token) isSpace() bool { return t.kind == newline || t.kind == indentation || t.kind == comment }

// indent is how deep the line that t starts is indented.
func (t token) indent() int {
	if t.kind == indentation {
		return t.end - t.start
	}
	return 0
}

// keptBytes is how much of a scalar is kept when it cannot be taken from the header as it stands: more than any reader of
// it looks at.
const keptBytes = 1 << 17

// keptText gathers a scalar's text, up to keptBytes.
type keptText []byte

func (k *keptText) add(text ...byte) {
	*k = append(*k, text[:min(len(text), keptBytes-len(*k))]...)
}

// addLineEnds adds what the line ends between two lines of text with no quotes read as: a space, or, with blank lines
// between them, a line end for each.
func (k *keptText) addLineEnds(blank int) {
	if blank == 0 {
		k.add(' ')
		return
	}
	k.add(bytes.Repeat([]byte("\n"), min(blank, keptBytes))...)
}
