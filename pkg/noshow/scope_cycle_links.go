package noshow

import "slices"

// nameLostThroughCycle names the link that ends the way to path, below a link to a folder that it lies in, because it leads to
// nothing or out of the repository, or says why path is not checked where no link does. It looks at each entry on the way by
// the path at which that is read, as the walk of a full run does, which leaves the run what it needs to look behind the link
// back up.
func (w *walker) nameLostThroughCycle(path string) {
	real, last := ".", lookedOpen
	for _, at := range foldersDownTo(path)[1:] {
		entry := joinRepoPath(real, baseName(at))
		folder := w.folderFor(entry)
		if folder.state != lookedOpen && folder.state != lookedCycle {
			w.nameEndBehindCycle(path, folder.state)
			w.nameLostLink(entry)
			w.scope.lostBehind[entry] = w.scope.named[entry]
			return
		}
		target, ok := w.lookBehind(entry)
		if !ok {
			return
		}
		if folder.state == lookedOpen && target.real != entry && !w.scope.passed[entry] {
			w.scope.passed[entry] = true
			w.dirLinks = append(w.dirLinks, dirLink{path: entry, target: target.real})
		}
		real, last = target.real, folder.state
	}
	w.nameEndBehindCycle(path, last)
}

// skippedAt reports whether the walk skips a folder on the way to path by its name there. One that is skipped only by the name at
// which it is read, a full run enters through the link that leads to it.
func (w *walker) skippedAt(path string) bool {
	return slices.ContainsFunc(foldersDownTo(path)[1:], func(at string) bool { return w.skipped(folderOf(at), baseName(at)) })
}

// nameEndBehindCycle says why path is not checked, where the way to it ends in state.
func (w *walker) nameEndBehindCycle(path string, state lookedState) {
	switch state {
	case lookedMissing:
		w.notChecked(path, ReasonNotExist)
	case lookedSkipped:
		w.notChecked(path, ReasonSkipped)
		w.scope.missing = w.scope.missing || !w.skippedAt(path)
	case lookedIgnored:
		w.noticeIgnoredName(path)
	case lookedOpen:
		w.notChecked(path, ReasonNotRegular)
	}
}
