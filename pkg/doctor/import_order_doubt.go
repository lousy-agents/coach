package doctor

import (
	"maps"
	"slices"
)

// noteLate notes which files with imports file leads to first at the last hop, by the way a session takes through what
// file leads to, had it read none of those that the order of the rules leaves open. The run takes each such file by its
// shortest way (load), so where a shorter one is there, another order may load less. It returns false when the run must
// stop.
func (o *importOrder) noteLate(file int) bool {
	defer o.alone.backTo(0)
	return o.goAlone(file, 0)
}

func (o *importOrder) goAlone(file, hop int) bool {
	o.alone.mark(file)
	if hop == o.maxHops {
		o.markLate(file)
		return true
	}
	for _, target := range o.targets[file] {
		if !o.tick() || !o.met.has[target] && !o.alone.has[target] && !o.goAlone(target, hop+1) {
			return false
		}
	}
	return true
}

func (o *importOrder) markLate(file int) {
	if !o.imports[file] {
		return
	}
	if o.late[o.doubt] == nil {
		o.late[o.doubt] = map[int]bool{}
	}
	o.late[o.doubt][file] = true
}

// openIn returns the files with imports that load near enough by their shortest way, and that another order of the rules
// of folder may first meet too far down, or never: those that the order leaves late, and any that they lead to. A file
// that none of them leads to is loaded in every order.
func (o *importOrder) openIn(folder string) []int {
	queue := slices.DeleteFunc(slices.Sorted(maps.Keys(o.late[folder])), func(file int) bool { return o.hops[file] == o.maxHops })
	below := newTrail(len(o.hops))
	for _, file := range queue {
		below.mark(file)
	}
	for at := 0; at < len(below.marked) && o.tickEach(o.targets[below.marked[at]]); at++ {
		for _, target := range o.targets[below.marked[at]] {
			below.mark(target)
		}
	}
	return slices.DeleteFunc(below.marked, func(file int) bool {
		isSure := o.sure[file] >= 0 && o.sure[file] < o.maxHops
		return isSure || !o.imports[file] || o.hops[file] < 0 || o.hops[file] == o.maxHops
	})
}
