package doctor

import (
	"slices"
	"strings"
)

// tooDeep reports, with a notice, a subdirectory of parent that lies deeper than max_depth.
func (w *walker) tooDeep(parent walkDir, path string) bool {
	if parent.depth < w.limits.MaxDepth {
		return false
	}
	w.notice(NoticeLimitReached, path, NoticeDetail{Limit: "max_depth", Value: int64(w.limits.MaxDepth)})
	return true
}

// skipped reports whether the spec skips a directory named name inside parent. It looks only at names inside the
// tree, as a harness sees them: the root has no name here, so a scan rooted in a directory named tests walks its
// fixtures child (DR-6).
func (w *walker) skipped(parent, name string) bool {
	if slices.Contains(w.spec.Skips.DirectoryNames, name) {
		return true
	}
	if parent == "." {
		return false
	}
	pair := parentChildDirectory{Parent: parent[strings.LastIndex(parent, "/")+1:], Child: name}
	return slices.Contains(w.spec.Skips.ParentChildDirectories, pair)
}
