package doctor_test

import (
	"path"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
)

// referenceRun walks a tree the plain way: it copies through every link the walk meets, and follows a link inside a
// copy only where some path the copy could take below its target, never back into a real folder already on it,
// reaches an agent file or what leaves one undecided (consensus panel Q15, before Q18 widened the search), with no
// memo, no agent contexts and no shortcuts, so its cost is exponential but its answer is easy to check. The
// differential spec checks the library's agent files and completeness against it.
type referenceRun struct {
	tree   referenceTree
	limits doctor.Limits
	// chainAware starts a search with the real folders the copy is inside on its path, as a copy that knows its chain
	// would; without it a search starts from the link's target alone, as spec.md documents for this version.
	chainAware bool
	files      map[string]bool
	notices    []doctor.Notice
	walked     map[string]bool
	counted    map[string]bool
	noticed    map[string]bool
	cycles     map[string]string
	dirLinks   []referenceLink
	entries    int
	copies     int
	stopped    bool
}

// referenceLink is a link to a folder the walk met: where it is, how deep its copy starts and where it leads.
type referenceLink struct {
	path   string
	depth  int
	target string
}

// referenceResult is the part of a report the reference works out.
type referenceResult struct {
	files   []string
	agent   []string
	notices []string
}

func runReference(tree fstest.MapFS, limits doctor.Limits, chainAware bool) referenceResult {
	return runReferenceOn(newReferenceTree(tree), limits, chainAware)
}

func runReferenceOn(tree referenceTree, limits doctor.Limits, chainAware bool) referenceResult {
	r := newReferenceRun(tree, limits, chainAware)
	r.walk(".", 0)
	r.copyLinks()
	for _, at := range r.cycles {
		r.notice(doctor.NoticeSymlinkCycle, at, doctor.NoticeDetail{})
	}
	return r.result()
}

func newReferenceRun(tree referenceTree, limits doctor.Limits, chainAware bool) *referenceRun {
	return &referenceRun{
		tree: tree, limits: limits, chainAware: chainAware, files: map[string]bool{},
		walked: map[string]bool{}, counted: map[string]bool{}, noticed: map[string]bool{}, cycles: map[string]string{},
	}
}

func (r *referenceRun) notice(code doctor.NoticeCode, at string, detail doctor.NoticeDetail) {
	r.notices = append(r.notices, doctor.Notice{Code: code, Path: at, Detail: detail})
}

// walk lists the real folder dir at depth, counting each entry against max_entries in name order.
func (r *referenceRun) walk(dir string, depth int) {
	r.walked[dir] = true
	for _, name := range r.tree.names(dir) {
		if r.stopped || r.entryLimit(dir) {
			return
		}
		p := joinPath(dir, name)
		switch {
		case r.tree.files[p]:
			r.files[p] = true
		case doctor.SkipsName(path.Base(dir), name):
		case r.tree.dirs[p] && r.tooDeep(depth, p):
		case r.tree.dirs[p]:
			r.walk(p, depth+1)
		default:
			r.walkLink(dir, p, depth)
		}
	}
}
