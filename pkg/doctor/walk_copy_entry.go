package doctor

import "slices"

// copyEntry copies one entry of dir. A link to a folder is decided when the copy reaches it, in byte order of paths,
// so the search's entries count in that order (review round 3, R3-M2). A link to the root is a cycle whatever it holds,
// so it is never searched; any other link to a folder the copy is already inside is a cycle only where following it
// would matter, as a link the copy does not follow gets no notice (consensus panel Q15).
func (w *walker) copyEntry(dir walkDir, cut string, chain []string, item planItem) {
	if !w.step() {
		return
	}
	e := item.entry
	alias := dir.path + "/" + e.name
	if w.skipIgnored(dir, e.name, alias, shapeOfEntry(e)) {
		return
	}
	if e.kind == entryDirLink && !w.followedLink(dir, cut, chain, item) {
		return
	}
	switch {
	case w.copyLimitReached(cut):
		return
	case e.kind == entryFile:
		w.admit(alias, e.target.real)
		return
	case w.copyTooDeep(dir, alias, joinRepoPath(dir.real, e.name)):
		return
	}
	child := walkDir{
		path: alias, real: joinRepoPath(dir.real, e.name), depth: dir.depth + 1, ctx: w.contexts.child(dir.ctx, e.name),
		ignore: dir.ignore,
	}
	if e.kind == entryDirLink {
		child.real, cut = e.target.real, alias
	}
	w.copyDir(child, cut, append(slices.Clip(chain), child.real))
}
