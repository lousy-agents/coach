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
		dir := walkDir{path: link.path, real: link.target, depth: link.depth, ctx: w.contexts.of(link.path), ignore: link.ignore}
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
	if dir.ignore, ok = w.framesInside(dir, d); !ok {
		return
	}
	plan := w.copyPlan(dir, entries, d.walked)
	if first {
		w.firstCopyNotices(dir.path, d, entries, plan)
	}
	w.undecidedNamesAt(dir, plan)
	w.copyItems(dir, cut, chain, plan)
}
