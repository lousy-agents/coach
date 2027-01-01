package yamlblock

import (
	"bytes"
	"strings"

	"go.yaml.in/yaml/v4"
)

// Span is where a value is written, as offsets in the block.
type Span struct{ Start, End int }

// scalarSpan returns where the scalar or alias n, which the parser placed at from, starts and ends in block, without its
// anchor and tag.
func scalarSpan(block []byte, from int, n *yaml.Node) (start, end int) {
	if n.Kind == yaml.AliasNode {
		return from, plainEnd(block, from, 1+len([]rune(n.Value)))
	}
	start = skipProperties(block, from)
	letters := len([]rune(strings.Map(dropSpace, n.Value)))
	switch {
	case n.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle) != 0:
		return start, quotedEnd(block, start)
	case n.Style&(yaml.LiteralStyle|yaml.FoldedStyle) != 0:
		if header := bytes.IndexAny(block[start:], "\r\n"); header >= 0 && letters > 0 {
			return start, plainEnd(block, start+header, letters)
		}
		return start, start + 1
	}
	return start, plainEnd(block, start, letters)
}

func dropSpace(r rune) rune {
	switch r {
	case ' ', '\t', '\r', '\n':
		return -1
	}
	return r
}
