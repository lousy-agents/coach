package doctor

// closingLines holds, for one fence character and length, the lines that can close such a fence, in text order, and
// a cursor that moves forward only, so all lookups together read each line once.
type closingLines struct {
	starts, ends []int
	cursor       int
}

// firstEndFrom returns where the first line at or after from ends, and how many lines it stepped past.
func (c *closingLines) firstEndFrom(from int) (int, bool, int) {
	steps := 0
	for c.cursor < len(c.starts) && c.starts[c.cursor] < from {
		c.cursor++
		steps++
	}
	if c.cursor == len(c.starts) {
		return 0, false, steps
	}
	return c.ends[c.cursor], true, steps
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

// closingEnd returns where the line that closes a fence of char and length, whose body starts at bodyStart, ends, and
// the steps the search took: one for each length tried and each closing line stepped past, which RunCountingWork
// counts, so a search that grew faster than the text would show (review round 1, M10).
func closingEnd(closers fenceClosers, char byte, length, bodyStart int) (int, bool, int) {
	steps := 0
	for try := length; try >= minFenceLength; try-- {
		end, found, stepped := closers.firstEndFrom(closingKey{char: char, length: try}, bodyStart)
		steps += 1 + stepped
		if found {
			return end, true, steps
		}
	}
	return 0, false, steps
}

// firstEndFrom returns where the first line of key's character and length at or after from ends, and how many lines
// it stepped past.
func (f fenceClosers) firstEndFrom(key closingKey, from int) (int, bool, int) {
	closing := f[key]
	if closing == nil {
		return 0, false, 0
	}
	return closing.firstEndFrom(from)
}
