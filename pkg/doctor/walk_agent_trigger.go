package doctor

// followsLink reports whether the copy of dir follows the link e to a folder: whether a folder reachable below its
// target is loud, holding an agent file at the path a copy would give it or an entry a copy would report as leaving a
// check undecided (consensus panel Q15 and Q18). Reachable means through subfolders and links, skipped names aside,
// ignoring max_depth and the folders the copy is already inside, so the answer may follow a link that leads to no
// agent file, which adds only what the copy then finds, but never leaves one out. The copy asks only when it reaches
// the link, in byte order of paths, and before it checks the link for a cycle, because a link it would not follow
// gets no cycle notice; so the search's entries count against max_entries in that order (review round 3, R3-M2). It
// reports false as its second result when the walk must stop.
func (w *walker) followsLink(dir walkDir, e orderedEntry, cut string) (bool, bool) {
	view := folderView{real: e.target.real, ctx: w.contexts.child(dir.ctx, e.name), pair: w.pairParent(e.name)}
	isQuiet, ok := w.isQuiet(view, cut)
	if isQuiet && w.onQuiet != nil {
		w.onQuiet(dir.path+"/"+e.name, e.target.real)
	}
	return !isQuiet, ok
}

// countListing counts, against max_entries, the entries of a folder that only a copy or a search examines, once per
// run and before any of its links is read, or stops the walk with a notice at cut when they do not fit. The walk
// counted the entries of a folder it listed itself (review round 3, R3-M3).
func (w *walker) countListing(real, cut string) bool {
	d := w.dirs[real]
	if d.walked || w.copies.counted[real] {
		return true
	}
	w.copies.counted[real] = true
	if w.entries+len(d.entries) <= w.limits.MaxEntries {
		w.entries += len(d.entries)
		return true
	}
	w.entries = w.limits.MaxEntries
	return !w.entryLimitReached(cut)
}
