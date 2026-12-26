package claudefront

import (
	"bytes"

	"github.com/lousy-agents/coach/pkg/doctor/internal/jstext"
)

// writesMergeKey reports a << with a colon after it, past at most one quote and white space, wherever it stands: in a comment
// or a text too.
func writesMergeKey(block []byte) bool {
	for from := 0; ; from++ {
		length := bytes.Index(block[from:], []byte("<<"))
		if length < 0 {
			return false
		}
		from += length
		end := from + len("<<")
		if end < len(block) && (block[end] == '"' || block[end] == '\'') {
			end++
		}
		if end = jstext.SpaceEnd(block, end); end < len(block) && block[end] == ':' {
			return true
		}
	}
}

// cutKey splits a line that is a key of ASCII letters, dashes and underscores at the margin, its colon, white space and a
// value. value is nil for any other line.
func cutKey(line []byte) (key, value []byte) {
	end := 0
	for end < len(line) && isKeyByte(line[end]) {
		end++
	}
	if end == 0 || end == len(line) || line[end] != ':' {
		return nil, nil
	}
	start := jstext.SpaceEnd(line, end+1)
	if start == end+1 || bytes.ContainsAny(line[start:], "\r\u2028\u2029") {
		return nil, nil
	}
	return line[:end], line[start:]
}

func isKeyByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || c == '_' || c == '-'
}
