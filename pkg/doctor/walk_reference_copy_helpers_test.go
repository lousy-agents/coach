package doctor_test

import (
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// copyLinks copies each link to a folder the walk met, in byte order of the links' paths.
func (r *referenceRun) copyLinks() {
	slices.SortFunc(r.dirLinks, func(a, b referenceLink) int { return strings.Compare(a.path+"/", b.path+"/") })
	for _, link := range r.dirLinks {
		if r.stopped {
			return
		}
		r.copy(referenceCopy{at: link.path, real: link.target, depth: link.depth, cut: link.path,
			chain: []string{path.Dir(link.path), link.target}})
	}
}

// referenceCopy is one folder a copy reaches: where a harness sees it, the real folder, how deep it is, the link whose
// copy a limit cuts, and the real folders the copy is inside.
type referenceCopy struct {
	at, real string
	depth    int
	cut      string
	chain    []string
}

func (c referenceCopy) into(name, real, cut string) referenceCopy {
	return referenceCopy{at: c.at + "/" + name, real: real, depth: c.depth + 1, cut: cut,
		chain: append(slices.Clip(c.chain), real)}
}

// copy copies the real folder c.real to c.at, entry by entry in byte order of their paths.
func (r *referenceRun) copy(c referenceCopy) {
	if !r.countListing(c.real, c.cut) {
		return
	}
	for _, name := range r.tree.keyed(c.real) {
		if r.stopped {
			return
		}
		r.copyEntry(c, name)
	}
}

func (r *referenceRun) copyEntry(c referenceCopy, name string) {
	at, rp := c.at+"/"+name, joinPath(c.real, name)
	switch {
	case r.tree.files[rp]:
		r.copyFile(c, at)
	case doctor.SkipsName(path.Base(c.at), name):
	case r.tree.dirs[rp]:
		r.copyFolder(c, name, rp, rp, c.cut)
	default:
		r.copyLink(c, name, rp)
	}
}

func (r *referenceRun) copyFile(c referenceCopy, at string) {
	if !r.copyLimit(c.cut) {
		r.files[at] = true
	}
}

// copyFolder counts a folder, or a followed link to one, and copies it, unless it lies deeper than max_depth, which
// gets one notice for each real entry, at the first of its paths in byte order.
func (r *referenceRun) copyFolder(c referenceCopy, name, entry, real, cut string) {
	switch {
	case r.copyLimit(c.cut):
	case c.depth >= r.limits.MaxDepth:
		if r.firstNotice("max_depth:" + entry) {
			r.notice(doctor.NoticeLimitReached, c.at+"/"+name, doctor.NoticeDetail{Limit: "max_depth"})
		}
	default:
		r.copy(c.into(name, real, cut))
	}
}

func (r *referenceRun) copyLink(c referenceCopy, name, rp string) {
	at := c.at + "/" + name
	target := r.tree.target(rp)
	switch {
	case target.real == "":
		r.copiedUnreachable(c, at, rp, target)
	case !target.isDir:
		r.copyFile(c, at)
	case target.real == ".":
		r.cycle(rp, at)
	case !r.matters(c, at, target.real):
	case slices.Contains(c.chain, target.real):
		r.cycle(rp, at)
	default:
		r.copyFolder(c, name, rp, target.real, at)
	}
}

// copiedUnreachable reports a link inside a copy that leads outside the tree or nowhere: where it would leave an
// agent file undecided, at the first such path in byte order, and in a folder the walk never listed, what the walk
// would have reported there, at the first path a copy reaches it.
func (r *referenceRun) copiedUnreachable(c referenceCopy, at, rp string, target referenceTarget) {
	atAgentPath := target.dangling() && doctor.MayHoldAgentFiles(at, false)
	walkWouldReport := !r.walked[c.real] && r.firstNotice("walk:"+rp)
	switch {
	case atAgentPath && r.firstNotice(rp):
		r.notice(doctor.NoticeSymlinkUnresolved, at, doctor.NoticeDetail{Reason: target.unresolved})
	case walkWouldReport && !atAgentPath:
		r.unreachable(at, target)
	}
}
