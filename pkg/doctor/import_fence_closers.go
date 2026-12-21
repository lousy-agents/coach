package doctor

// closingLines holds, for one fence character and length, the lines that can close such a fence, in text order, and
// a cursor that moves forward only, so all lookups together read each line once.
type closingLines struct {
	starts, ends []int
	cursor       int
}

func (c *closingLines) firstEndFrom(from int) (int, bool) {
	for c.cursor < len(c.starts) && c.starts[c.cursor] < from {
		c.cursor++
	}
	if c.cursor == len(c.starts) {
		return 0, false
	}
	return c.ends[c.cursor], true
}

type closingKey struct {
	char   byte
	length int
}

// fenceClosers indexes the lines that can close a fence by their character and length.
type fenceClosers map[closingKey]*closingLines

func (f fenceClosers) add(key closingKey, start, end int) {
	if f[key] == nil {
		f[key] = &closingLines{}
	}
	f[key].starts = append(f[key].starts, start)
	f[key].ends = append(f[key].ends, end)
}

func closingEnd(closers fenceClosers, char byte, length, bodyStart int) (int, bool) {
	for try := length; try >= minFenceLength; try-- {
		if end, found := closers.firstEndFrom(closingKey{char: char, length: try}, bodyStart); found {
			return end, true
		}
	}
	return 0, false
}

// firstEndFrom returns where the first line of key's character and length at or after from ends.
func (f fenceClosers) firstEndFrom(key closingKey, from int) (int, bool) {
	closing := f[key]
	if closing == nil {
		return 0, false
	}
	return closing.firstEndFrom(from)
}
