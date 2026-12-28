package yamlblock

import (
	"bytes"
	"unicode/utf8"
)

// skipProperties returns where the content that has an anchor or a tag before it starts: at or after from.
func skipProperties(block []byte, from int) int {
	for from < len(block) && (block[from] == '&' || block[from] == '!') {
		for from < len(block) && bytes.IndexByte([]byte(" \t\r\n"), block[from]) < 0 {
			from++
		}
		from += len(block[from:]) - len(bytes.TrimLeft(block[from:], " \t\r\n"))
	}
	return from
}

// quotedEnd returns the offset right after the quote that closes the one at start.
func quotedEnd(block []byte, start int) int {
	if start >= len(block) {
		return len(block)
	}
	quote := block[start]
	for i := start + 1; i < len(block); i++ {
		switch {
		case block[i] == '\\' && quote == '"':
			i++
		case block[i] != quote:
		case quote == '\'' && i+1 < len(block) && block[i+1] == quote:
			i++
		default:
			return i + 1
		}
	}
	return len(block)
}

// plainEnd returns the offset right after the count-th character from start on that is no white space.
func plainEnd(block []byte, start, count int) int {
	end := start
	for i := start; i < len(block) && count > 0; {
		_, size := utf8.DecodeRune(block[i:])
		if bytes.IndexByte([]byte(" \t\r\n"), block[i]) < 0 {
			count--
			end = i + size
		}
		i += size
	}
	return end
}
