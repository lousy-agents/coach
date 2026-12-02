package projectmodel

import (
	"testing"
	"testing/fstest"
)

func forwardedPaths(t *testing.T, snapshot fstest.MapFS, roots ...string) []string {
	t.Helper()
	if len(roots) == 0 {
		roots = []string{"."}
	}
	collected := collectTSSidecarFiles(snapshot, roots, GoBudgets{})
	if len(collected.unreadable) > 0 {
		t.Errorf("a path the collector was sent to read is not there: %v", collected.unreadable)
	}
	paths := make([]string, 0, len(collected.files))
	for _, file := range collected.files {
		paths = append(paths, file.Path)
	}
	return paths
}

func countPath(paths []string, want string) int {
	n := 0
	for _, p := range paths {
		if p == want {
			n++
		}
	}
	return n
}
