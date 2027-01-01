package noshow

// ignoreMatching counts the steps of matching paths against ignore patterns: one for each pattern tried, one for each
// element of a wildcard pattern compared at one place of the path, and one for each 64 bytes of a path searched for a literal.
// It is how max_ignore_steps bounds a run by the tree and the patterns alone, never by the machine's speed. It passes the
// steps on in groups, so that a plain name costs little more than comparing it.
type ignoreMatching struct {
	// spend counts steps taken in the ignore file source and reports whether the run may take more. A nil one never stops.
	spend   func(source *ignoreSource, steps int) bool
	source  *ignoreSource
	pending int
	stopped bool
	// cells and match are what each match in turn uses for its wildMemo.
	cells []uint32
	match uint32
}

// ignoreSource is a file of ignore patterns and how many steps the run took to match them. name is its path, or, for
// content the caller passed, the name inputs.ignore_sources gives it.
type ignoreSource struct {
	name  string
	steps int
}

// stepsPerSpend is how many steps are counted together. The run looks at its context between groups, so a group stays
// short enough to finish at once.
const stepsPerSpend = 64

// begin starts counting for one path against the patterns of source.
func (m *ignoreMatching) begin(source *ignoreSource) {
	m.source, m.pending, m.stopped = source, 0, false
}

// step counts one step and reports whether matching may go on.
func (m *ignoreMatching) step() bool {
	m.pending++
	if m.pending < stepsPerSpend {
		return !m.stopped
	}
	return m.settle()
}

// search counts looking through n bytes of a path for a literal, which costs nothing more where they are few.
func (m *ignoreMatching) search(n int) bool {
	m.pending += n / searchBytesPerStep
	return m.pending < stepsPerSpend && !m.stopped || m.settle()
}

// searchBytesPerStep is how many bytes of a path are searched in about the time of any other step.
const searchBytesPerStep = 64

// settle passes on the steps counted so far and reports whether matching may go on.
func (m *ignoreMatching) settle() bool {
	if m.pending > 0 && m.spend != nil && !m.spend(m.source, m.pending) {
		m.stopped = true
	}
	m.pending = 0
	return !m.stopped
}
