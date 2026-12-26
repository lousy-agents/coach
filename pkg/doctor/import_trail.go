package doctor

// trail is a set of files that can be taken back to what it was.
type trail struct {
	has    []bool
	marked []int
}

func newTrail(size int) trail { return trail{has: make([]bool, size)} }

func (t *trail) mark(file int) {
	if !t.has[file] {
		t.has[file] = true
		t.marked = append(t.marked, file)
	}
}

// backTo takes the set back to its first count files.
func (t *trail) backTo(count int) {
	for _, file := range t.marked[count:] {
		t.has[file] = false
	}
	t.marked = t.marked[:count]
}
