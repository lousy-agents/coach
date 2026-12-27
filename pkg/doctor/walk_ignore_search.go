package doctor

// searchIgnoreFile returns the patterns of the real folder dir's own .gitignore for the search behind links, read
// through the same once-per-run cache as the walk and the copies, but without a notice: the search reports nothing.
// With a caller's matcher or with filtering off the search prunes nothing (consensus panel round 8, Q19 point 5).
func (w *walker) searchIgnoreFile(dir string, d *realDir) (ignoreList, bool) {
	if w.ignore.mode != ignoreBuiltin {
		return ignoreList{}, true
	}
	f, ok := w.folderIgnoreFile(dir, d)
	return ignoreList{ignoreRules: f.rules}, ok
}

// searchPrunes reports whether the search leaves e out because its folder's own .gitignore ignores it, and whether
// such an entry sits at or above an agent location at the path a copy would give it, which makes the folder loud so
// the copy still reports it. A folder's own .gitignore outranks every source above it, so whatever it ignores a copy
// ignores too, whatever path the copy reaches it by: the search can only keep more than a copy does, never less
// (consensus panel round 8, Q19 point 5). A link is matched as a file, as the copy matches it. cut is the link being
// copied, where the run says that it stopped when max_ignore_steps is used up here.
func (w *walker) searchPrunes(own ignoreList, view folderView, e orderedEntry, cut string) (pruned, agent bool) {
	if len(own.patterns) == 0 || e.kind == entryBadName {
		return false, false
	}
	p, found := own.lastMatch(e.name, e.kind == entrySubdir, w.ignore.builtin.matching)
	w.noteIgnoreSpent(cut)
	if !found || p.negative {
		return false, false
	}
	return true, w.spec.mayHoldAgentFiles(view.ctx+"/"+e.name, shapeOfEntry(e))
}
