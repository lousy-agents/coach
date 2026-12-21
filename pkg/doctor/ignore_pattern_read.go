package doctor

// trimTrailingSpaces drops trailing spaces, but not a space a backslash escapes, nor tabs (git's trim_trailing_spaces).
func trimTrailingSpaces(s string) string {
	lastSpace := -1
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case ' ':
			if lastSpace < 0 {
				lastSpace = i
			}
		case '\\':
			i++
			lastSpace = -1
		default:
			lastSpace = -1
		}
	}
	if lastSpace >= 0 {
		return s[:lastSpace]
	}
	return s
}

// readBytesPerStep is how many bytes of an ignore file count as one step of the run.
const readBytesPerStep = 16

// readCounter counts the bytes parseIgnoreFile has read as steps.
type readCounter struct {
	step    func() bool
	pending int
}

// add counts n more bytes read and reports whether reading may go on.
func (c *readCounter) add(n int) bool {
	for c.pending += n; c.pending >= readBytesPerStep; c.pending -= readBytesPerStep {
		if c.step != nil && !c.step() {
			return false
		}
	}
	return true
}
