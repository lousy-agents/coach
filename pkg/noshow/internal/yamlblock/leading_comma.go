package yamlblock

import "bytes"

// startsWithComma reports a block in which a line's content, or a list item's or key's value, starts with a comma. Bun's
// parser takes it for plain text and this one takes it for a mistake.
func startsWithComma(block []byte) bool {
	for from := 0; ; {
		at := bytes.IndexByte(block[from:], ',')
		if at < 0 {
			return false
		}
		if startsContent(block, from+at) {
			return true
		}
		from += at + 1
	}
}

// startsContent reports whether at is where the content of a line, a list item or a key starts in block.
func startsContent(block []byte, at int) bool {
	before := bytes.TrimRight(block[:at], " \t")
	if len(before) == 0 {
		return true
	}
	switch before[len(before)-1] {
	case '\n', '\r':
		return true
	case ':', '-', '?':
		return len(before) < at
	}
	return false
}
