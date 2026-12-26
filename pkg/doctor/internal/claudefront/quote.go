package claudefront

import (
	"bytes"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor/internal/yamlblock"
)

// quoteValues returns block with each tab that opens a line made two spaces, and double quotes put around each value on its
// key's own line that holds a character YAML may give a meaning. It reports false when Claude Code gives up instead, which
// it does over some values on a line that ends in CR LF.
func quoteValues(block []byte, tick func() bool) (*rewritten, bool) {
	again := &rewritten{text: make([]byte, 0, len(block)+len(block)/8), hasMergeKey: writesMergeKey(block)}
	for from := 0; from <= len(block); {
		end, next := len(block), len(block)+1
		if length := bytes.IndexByte(block[from:], '\n'); length >= 0 {
			end, next = from+length, from+length+1
		}
		if from > 0 {
			again.text = append(again.text, '\n')
		}
		if !again.addLine(block, from, end, tick) {
			return nil, false
		}
		from = next
	}
	return again, true
}

// addLine adds the line block[from:end], and reports false when Claude Code gives up over it.
func (r *rewritten) addLine(block []byte, from, end int, tick func() bool) bool {
	content, hasCR := bytes.CutSuffix(block[from:end], []byte("\r"))
	line := rewrittenLine{start: len(r.text), from: from}
	line.tabs = len(content) - len(bytes.TrimLeft(content, "\t"))
	content = content[line.tabs:]
	r.text = append(r.text, strings.Repeat("  ", line.tabs)...)
	key, value := []byte(nil), []byte(nil)
	if line.tabs == 0 {
		key, value = cutKey(content)
	}
	switch quoting := howToQuote(value, hasCR, tick); quoting {
	case giveUp:
		return false
	case putQuotes:
		if hasCR && r.hasMergeKey {
			return false
		}
		r.text = append(append(r.text, key...), ": "...)
		line.quote = len(r.text)
		line.value = yamlblock.Span{Start: from + len(content) - len(value), End: from + len(content)}
		r.text = appendQuoted(r.text, value)
	default:
		r.text = append(r.text, content...)
	}
	r.lines = append(r.lines, line)
	return true
}

func appendQuoted(text, value []byte) []byte {
	text = append(text, '"')
	for _, c := range value {
		if c == '\\' || c == '"' {
			text = append(text, '\\')
		}
		text = append(text, c)
	}
	return append(text, '"')
}
