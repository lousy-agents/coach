package codesignalcli

import (
	"io/fs"
	"path"
	"slices"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// goModulesAboveEmptyRoots is the go.mod files in the directories above the policy's roots, nearest first, when the roots
// held no module (roots_seen is 0, and so no file was seen): only then does project_roots_empty need them, so a scan that
// found its module reads nothing.
func goModulesAboveEmptyRoots(snapshot fs.FS, coverage projectmodel.Coverage, roots []string) []string {
	if !coverage.Complete || coverage.Counts["roots_seen"] != 0 {
		return nil
	}
	var found []string
	for _, root := range roots {
		for _, dir := range directoriesAbove(path.Clean(root)) {
			candidate := path.Join(dir, "go.mod")
			if info, err := fs.Stat(snapshot, candidate); err == nil && info.Mode().IsRegular() && !slices.Contains(found, candidate) {
				found = append(found, candidate)
			}
		}
	}
	return found
}

// directoriesAbove is the directories that contain dir, nearest first, ending at the repository root ".".
func directoriesAbove(dir string) []string {
	var above []string
	for dir != "." && dir != "/" {
		dir = path.Dir(dir)
		above = append(above, dir)
	}
	return above
}
