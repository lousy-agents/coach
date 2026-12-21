package doctor

func isBlankOrComment(line []byte) bool {
	for _, c := range line {
		switch c {
		case ' ', '\t':
		case '#':
			return true
		default:
			return false
		}
	}
	return true
}

func leadingSpaces(line []byte) int {
	n := 0
	for n < len(line) && line[n] == ' ' {
		n++
	}
	return n
}

// controlByte returns the offset of the first control character in text[start:end] other than a tab, or -1. A lone
// CR is one (OQ-15).
func controlByte(text []byte, start, end int) int {
	for i := start; i < end; i++ {
		if c := text[i]; (c < 0x20 && c != '\t') || c == 0x7F {
			return i
		}
	}
	return -1
}

// controlByte is controlByte that counts the work of the pass, so a long line never keeps the run from its context.
func (p *frontmatterParser) controlByte(start, end int) int {
	for chunk := start; chunk < end; chunk += utf8ChunkBytes {
		stop := min(chunk+utf8ChunkBytes, end)
		if bad := controlByte(p.text, chunk, stop); bad >= 0 {
			return bad
		}
		if !tickBytes(p.tick, stop-chunk) {
			p.stopped = true
			return -1
		}
	}
	return -1
}

func skipSpacesAndTabs(text []byte, start, end int) int {
	for start < end && isSpaceOrTab(text[start]) {
		start++
	}
	return start
}

func isSpaceOrTab(c byte) bool { return c == ' ' || c == '\t' }
