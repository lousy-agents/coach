package doctor

import "slices"

// folderSearch finds every set of steps at which a pattern can be after the path of a folder that is not the root of the
// disk. It takes each different set once, so the time it takes grows with the sets and not with the paths.
type folderSearch struct {
	steps matchSteps
	tick  func() bool
	seen  map[string]bool
	// queue holds the sets still to go on from, each reached inside a name or at the / before one.
	queue []folderSteps
	found [][]int
}

type folderSteps struct {
	at     []int
	inName bool
}

// folders returns the sets, in the order the search finds them. It stops when tick reports false.
func (m matchSteps) folders(tick func() bool) [][]int {
	search := folderSearch{steps: m, tick: tick, seen: map[string]bool{}}
	start := newStepSet(len(m.steps))
	m.enter(start, m.start)
	search.goOn('/', start.list)
	for len(search.queue) > 0 && tick() {
		next := search.queue[0]
		search.queue = search.queue[1:]
		if next.inName {
			search.goOn('/', next.at)
		}
		for _, char := range m.nameCharacters(next.at) {
			search.goOn(char, next.at)
		}
	}
	return search.found
}

// goOn takes char from the steps in at, and keeps where that leads when it is new. A set reached inside a name is also
// one the folder's path may end at.
func (s *folderSearch) goOn(char rune, at []int) {
	now, then := newStepSet(len(s.steps.steps)), newStepSet(len(s.steps.steps))
	now.list = at
	s.steps.take(char, now, then, s.tick)
	slices.Sort(then.list)
	next := folderSteps{at: then.list, inName: char != '/'}
	key := []byte{0}
	if next.inName {
		key[0] = 1
	}
	for _, step := range next.at {
		key = append(key, byte(step), byte(step>>8), byte(step>>16))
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

// nameCharacters returns one character of a name for each different way the steps in at can go on: those they name, and the
// first in and the first after each range. The NUL stands for those that none names, since no name in a pattern holds one.
func (m matchSteps) nameCharacters(at []int) []rune {
	characters := []rune{0}
	for _, step := range at {
		switch part := m.steps[step].part; {
		case m.steps[step].kind != stepMatch:
		case part.kind == partRune:
			characters = append(characters, part.char)
		case part.kind == partClass:
			for _, each := range part.class.ranges {
				characters = append(characters, each[0], each[1]+1)
			}
		}
	}
	slices.Sort(characters)
	return slices.DeleteFunc(slices.Compact(characters), func(char rune) bool { return char == '/' })
}
