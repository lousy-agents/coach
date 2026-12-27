package doctor

// copiedChild is the folder a copy of view enters through e, a subfolder or a link to a folder that the spec does not
// skip by e's name, or by view's name and e's as a skip pair. A link to the root is a cycle wherever a copy meets it,
// so a copy never enters it.
func (w *walker) copiedChild(view folderView, e orderedEntry) (folderView, bool) {
	if w.skippedName(view.pair, e.name) {
		return folderView{}, false
	}
	child := folderView{ctx: w.contexts.child(view.ctx, e.name), pair: w.pairParent(e.name)}
	switch e.kind {
	case entrySubdir:
		child.real = joinRepoPath(view.real, e.name)
	case entryDirLink:
		if e.target.real == "." {
			return folderView{}, false
		}
		child.real = e.target.real
	default:
		return folderView{}, false
	}
	return child, true
}

// decidesCopy reports an entry that by itself makes a copy of view's folder worth making: an agent file at the copy's
// path, or what a copy would report there as leaving a check undecided.
// What leaves a check undecided wherever the folder is, such as a link whose text cannot be read, counts only in a
// folder the walk never listed, because the walk reported it at its own path (review round 3, R3-M1). A link to the root
// counts, although no copy enters it, since agents look behind it.
func (w *walker) decidesCopy(view folderView, walked bool, e orderedEntry) bool {
	path := view.ctx + "/" + e.name
	switch e.kind {
	case entryDirLink:
		return e.target.real == "." && w.spec.mayHoldAgentFiles(path, shapeLink)
	case entryFile, entrySpecial:
		return w.spec.isAgentFile(path)
	case entryOutside:
		return w.spec.mayHoldAgentFiles(path, shapeLink)
	case entryUnresolved:
		return isDangling(e.target.reason) && w.spec.mayHoldAgentFiles(path, shapeLink) || !isDangling(e.target.reason) && !walked
	case entryBadName:
		return w.spec.isAgentFile(path) || mayHoldFiles(e.mode) && !walked
	}
	return false
}
