package yamlblock

import (
	"bytes"
	"unicode/utf8"
)

// places turns the parser's lines and columns, which count characters, into offsets in block. Looking places up in the
// order they stand in costs one pass over the block.
type places struct {
	block []byte
	// lines holds where each line starts.
	lines []int
	// line, column and at are the last place looked up.
	line, column, at int
}

func newPlaces(block []byte) *places {
	p := &places{block: block, lines: []int{0}, line: 1, column: 1}
	for rest := block; ; {
		_, after := cutLine(rest)
		if after == nil {
			return p
		}
		p.lines = append(p.lines, len(block)-len(after))
		rest = after
	}
}

func (p *places) offset(line, column int) int {
	if line > len(p.lines) {
		return len(p.block)
	}
	if line != p.line || column < p.column {
		p.line, p.column, p.at = line, 1, p.lines[line-1]
	}
	for p.column < column && p.at < len(p.block) {
		_, size := utf8.DecodeRune(p.block[p.at:])
		p.at += size
		p.column++
	}
	return p.at
}

// indentOf returns how many spaces line starts with.
func (p *places) indentOf(line int) int {
	if line > len(p.lines) {
		return 0
	}
	return leadingSpaces(p.block[p.lines[line-1]:])
}

// startsLine reports whether only white space stands before column on line.
func (p *places) startsLine(line, column int) bool {
	if line > len(p.lines) {
		return false
	}
	text := p.block[p.lines[line-1]:]
	return len(text)-len(bytes.TrimLeft(text, " \t")) >= column-1
}
