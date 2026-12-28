package noshow

// folderMatches works out which of the paths in asked a pattern matches from some of its steps. What some steps match is
// what each of them does, so it works out each step once, however many folders lead to it.
type folderMatches struct {
	matcher stepMatcher
	asked   []string
	byStep  map[int][]bool
	tick    func() bool
}

func newFolderMatches(pattern excludePattern, asked []string, tick func() bool) folderMatches {
	return folderMatches{matcher: newStepMatcher(pattern.steps), asked: asked, byStep: map[int][]bool{}, tick: tick}
}

// from reports, for each path, whether the pattern matches it from one of steps. ok is false once tick reported false.
func (m folderMatches) from(steps []int) (matched []bool, ok bool) {
	matched = make([]bool, len(m.asked))
	for _, step := range steps {
		if m.byStep[step] == nil {
			m.byStep[step] = m.fromStep(step)
		}
		if !m.tick() {
			return nil, false
		}
		for i, isMatch := range m.byStep[step] {
			matched[i] = matched[i] || isMatch
		}
	}
	return matched, m.tick()
}

func (m folderMatches) fromStep(step int) []bool {
	matched := make([]bool, len(m.asked))
	for i, path := range m.asked {
		if !m.tick() {
			break
		}
		matched[i] = m.matcher.match([]int{step}, path, m.tick)
	}
	return matched
}
