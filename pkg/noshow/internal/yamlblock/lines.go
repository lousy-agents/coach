package yamlblock

import "bytes"

// cutLine returns block's first line, without its end, and what follows it.
func cutLine(block []byte) (line, rest []byte) {
	end := bytes.IndexAny(block, "\r\n")
	if end < 0 {
		return block, nil
	}
	after := end + 1
	if block[end] == '\r' && after < len(block) && block[after] == '\n' {
		after++
	}
	return block[:end], block[after:]
}

// leadingSpaces is how many spaces text starts with.
func leadingSpaces(text []byte) int { return len(text) - len(bytes.TrimLeft(text, " ")) }
