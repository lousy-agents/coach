package noshow_test

import (
	"io/fs"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
)

// isDeadLink reports a link of tree that leads to nothing.
func isDeadLink(tree fstest.MapFS, name string) bool {
	entry, found := tree[name]
	if !found || entry.Mode&fs.ModeSymlink == 0 {
		return false
	}
	real := realIn(tree, name)
	return real == "" || real != "." && !isTaken(tree, real)
}

// deadLinksFound counts the findings of report at those of paths that are links to nothing.
func deadLinksFound(tree fstest.MapFS, report noshow.Report, paths []string) int {
	dead := slices.DeleteFunc(slices.Clone(paths), func(path string) bool { return !isDeadLink(tree, path) })
	return len(findingsAt(report, dead))
}
