package noshow

import (
	"bytes"
	"strconv"

	"github.com/lousy-agents/coach/pkg/noshow/internal/vscodefront"
)

// isOnlyUnquotedStar reports an applyTo that starts with a star and has no quotes, in a block that YAML reads as VS Code does
// once the value has them. Its line starts with the key and a space, which is where Copilot's command-line tool 1.0.63 looks
// for it (docs/noshow/frontmatter-readers.md).
func isOnlyUnquotedStar(block []byte, entry vscodefront.Entry, tick func() bool) bool {
	value, start, end := entry.Text.Text, entry.Text.Start, entry.Text.End
	if !bytes.HasPrefix(value, []byte("*")) || !bytes.Equal(value, block[start:end]) || !startsLineAsKey(block, entry.Key.Start) {
		return false
	}
	quoted := make([]byte, 0, len(block)+len(value)/8)
	quoted = append(quoted, block[:start]...)
	quoted = strconv.AppendQuote(quoted, string(value))
	quoted = append(quoted, block[end:]...)
	written, _, err := yamlValue(quoted, tick)
	return err == nil && written == string(value)
}

// startsLineAsKey reports whether applyTo stands at at in block, at the margin, before a colon and a space or tab.
func startsLineAsKey(block []byte, at int) bool {
	if at > 0 && block[at-1] != '\n' {
		return false
	}
	after, found := bytes.CutPrefix(block[at:], []byte(applyToKey+":"))
	return found && len(after) > 0 && isSpaceOrTab(after[0])
}
