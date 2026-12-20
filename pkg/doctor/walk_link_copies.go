package doctor

import (
	"path"
	"slices"
	"strings"
)

// followDirectoryLinks copies, for each link to a directory the walk met, the files below the directory to the link's
// path, where a harness loads them too. It never lists a directory again: each is listed once and copied to every path
// that reaches it, so a farm of folders linking to each other costs work in proportion to the tree and the copies
// (DR-20). Links are taken in byte order of their paths, so the copies count against max_entries in the same order
// whatever order an FS lists folders in (DR-3).
func (w *walker) followDirectoryLinks() {
	links := slices.Clone(w.dirLinks)
	slices.SortFunc(links, func(a, b dirLink) int { return strings.Compare(a.path+"/", b.path+"/") })
	for _, link := range links {
		if w.stopped {
			return
		}
		chain := []string{path.Dir(link.real), link.target}
		dir := walkDir{path: link.path, real: link.target, depth: link.depth, ctx: w.contexts.of(link.path)}
		w.copyDir(dir, link.path, chain)
	}
}

// copyDir copies the real folder dir.real to dir.path. cut names the link whose copy max_entries cuts, and chain the
// real folders the copy is already inside, so a link back to one of them is a cycle.
func (w *walker) copyDir(dir walkDir, cut string, chain []string) {
	d, ok := w.lookDir(dir.real)
	if !ok || !w.countListing(dir.real, cut) {
		return
	}
	first := !d.walked && !d.copied
	d.copied = true
	if d.err != nil {
		w.firstCopyListingNotice(dir.path, d, first)
		return
	}
	entries, ok := w.orderedEntries(dir.real, d)
	if !ok {
		return
	}
	plan := w.copyPlan(dir, entries, d.walked)
	if first {
		w.firstCopyNotices(dir.path, d, entries, plan)
	}
	w.undecidedNamesAt(dir, plan)
	w.copyItems(dir, cut, chain, plan)
}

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
	child := walkDir{path: alias, real: joinRepoPath(dir.real, e.name), depth: dir.depth + 1, ctx: w.contexts.child(dir.ctx, e.name)}
	if e.kind == entryDirLink {
		child.real, cut = e.target.real, alias
	}
	w.copyDir(child, cut, append(slices.Clip(chain), child.real))
}
