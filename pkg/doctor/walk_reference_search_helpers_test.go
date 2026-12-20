package doctor_test

import (
	"slices"
)

// matters reports whether a copy at at of the real folder target, reached through a link in c, would meet an agent
// file or what leaves one undecided on some path below, whatever max_depth: a max_depth cut alone does not make a link
// worth following (consensus panel Q18). Like the copy it does not follow a link back to a real folder on its path,
// which starts with the copy's chain when the run is chain aware.
func (r *referenceRun) matters(c referenceCopy, at, target string) bool {
	onPath := []string{target}
	if r.chainAware {
		onPath = append(slices.Clone(c.chain), target)
	}
	return r.search(c.cut, target, at, onPath)
}

// search lists real, then reports whether one of its entries decides at at, and else whether a folder below does.
func (r *referenceRun) search(cut, real, at string, onPath []string) bool {
	if !r.countListing(real, cut) {
		return false
	}
	names := r.tree.keyed(real)
	if slices.ContainsFunc(names, func(name string) bool { return r.decides(real, at, name) }) {
		return true
	}
	for _, name := range names {
		if r.stopped {
			return false
		}
		if r.below(cut, real, at, name, onPath) {
			return true
		}
	}
	return false
}
