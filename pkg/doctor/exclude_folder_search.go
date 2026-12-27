package doctor

import "slices"

// folderSearch finds every set of steps at which a pattern can be after the path of a folder that is not the root of the
// disk. It takes each different set once, so the time it takes grows with the sets and not with the paths.
type folderSearch struct {
	steps matchSteps
	// classes holds a number for each step, the same for steps that lead to the same answers, so that two sets with the same
	// numbers count as one. A step with deadStep leads to none, and does not count.
	classes stepNumbers
	tick    func() bool
	// now and then are the sets each step of the search works in.
	now, then *stepSet
	seen      map[string]bool
	// queue holds the sets still to go on from, each reached inside a name or at the / before one.
	queue []folderSteps
	found [][]int
}

type folderSteps struct {
	at     []int
	inName bool
}

// folders returns the sets, in the order the search finds them. ok is false when tick ended the search.
func (m matchSteps) folders(classes stepNumbers, tick func() bool) (found [][]int, ok bool) {
	search := folderSearch{steps: m, classes: classes, tick: tick, now: newStepSet(len(m.steps)), then: newStepSet(len(m.steps)), seen: map[string]bool{}}
	start := newStepSet(len(m.steps))
	m.enter(start, m.start)
	search.goOn('/', start.list)
	for len(search.queue) > 0 {
		if !tick() {
			return nil, false
		}
		next := search.queue[0]
		search.queue = search.queue[1:]
		if next.inName {
			search.goOn('/', next.at)
		}
		for _, char := range m.nameCharacters(next.at) {
			search.goOn(char, next.at)
		}
	}
	return search.found, tick()
}

// goOn takes char from the steps in at, and keeps where that leads when it is new. A set reached inside a name is also
// one the folder's path may end at.
func (s *folderSearch) goOn(char rune, at []int) {
	s.now.list = append(s.now.list[:0], at...)
	s.then.clear()
	s.steps.take(char, s.now, s.then, s.tick)
	slices.Sort(s.then.list)
	next := folderSteps{at: slices.Clone(s.then.list), inName: char != '/'}
	key := []byte{0}
	if next.inName {
		key[0] = 1
	}
	for _, class := range s.classes.of(next.at) {
		key = append(key, byte(class), byte(class>>8), byte(class>>16))
	}
	if s.seen[string(key)] {
		return
	}
	s.seen[string(key)] = true
	if next.inName {
		s.found = append(s.found, next.at)
	}
	if len(next.at) > 0 || !next.inName {
		s.queue = append(s.queue, next)
	}
}
