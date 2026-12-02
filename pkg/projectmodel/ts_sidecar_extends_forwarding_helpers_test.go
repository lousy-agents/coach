package projectmodel

import (
	"testing"
	"testing/fstest"
)

func forwardedPaths(t *testing.T, snapshot fstest.MapFS) []string {
	t.Helper()
	collected := collectTSSidecarFiles(snapshot, []string{"."}, GoBudgets{})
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
