package doctor

// stepSet is a set of steps, in the order they were added.
type stepSet struct {
	list []int
	has  []bool
}

func newStepSet(size int) *stepSet { return &stepSet{has: make([]bool, size)} }

func (s *stepSet) add(step int) {
	if !s.has[step] {
		s.has[step] = true
		s.list = append(s.list, step)
	}
}

func (s *stepSet) clear() {
	for _, step := range s.list {
		s.has[step] = false
	}
	s.list = s.list[:0]
}
