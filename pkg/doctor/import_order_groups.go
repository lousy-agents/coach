package doctor

import "slices"

// load reads the files of group, which a session loads one after another in an order the run does not know. Files
// that share no file with imports are read the same whatever the order. Any other is taken by its shortest way, so that
// an import is called too deep only where every order makes it so. It returns false when the run must stop.
func (o *importOrder) load(group []int) bool {
	group = slices.DeleteFunc(slices.Compact(slices.Sorted(slices.Values(group))), func(file int) bool { return o.met.has[file] })
	if len(group) == 1 && len(o.doubtful.marked) == 0 {
		return o.read(group[0], 0)
	}
	ways := make([][]importWay, len(group))
	for i, file := range group {
		var ok bool
		if ways[i], ok = o.shortestWays(file); !ok {
			return false
		}
	}
	unsure := o.sharing(ways)
	for i, file := range group {
		if !unsure[i] && !o.read(file, 0) {
			return false
		}
	}
	for i := range group {
		if unsure[i] {
			o.meetAll(ways[i])
		}
	}
	return true
}

// meetAll takes every file of ways by its shortest way, and doubts from then on where each is read.
func (o *importOrder) meetAll(ways []importWay) {
	for _, way := range ways {
		o.meet(way.file, way.hop)
		o.doubtful.mark(way.file)
	}
}
