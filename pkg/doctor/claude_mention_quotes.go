package doctor

import (
	"bytes"
	"unicode/utf8"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// quoteCursor finds the double quotes around places in text that come in increasing order.
type quoteCursor struct {
	text []byte
	// before is the last quote before the place, -1 when there is none, and after the first at or after it, the text's end
	// when there is none.
	before, after int
}

func (c *quoteCursor) moveTo(at int) {
	for c.after < at {
		c.before = c.after
		next := bytes.IndexByte(c.text[c.after+1:], '"')
		if next < 0 {
			c.after = len(c.text)
			return
		}
		c.after += 1 + next
	}
}

// isInPath reports whether the place is in a path in quotes, one that starts with @", where Claude Code reads no other
// mention (Claude Code 2.1.358). A quote that opens another text ends none.
func (c *quoteCursor) isInPath() bool {
	if c.before < 1 || c.text[c.before-1] != '@' || c.after == len(c.text) {
		return false
	}
	last, _ := utf8.DecodeLastRune(c.text[:c.after])
	next, size := utf8.DecodeRune(c.text[c.after+1:])
	return !(jstext.IsSpace(last) || last == '@') || size == 0 || jstext.IsSpace(next)
}
