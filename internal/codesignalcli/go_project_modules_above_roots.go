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
			found = appendNew(found, goModIn(snapshot, dir))
		}
	}
	return found
}

// goModIn is the path of the go.mod in dir, or "" when dir holds no regular file of that name.
func goModIn(snapshot fs.FS, dir string) string {
	candidate := path.Join(dir, "go.mod")
	if info, err := fs.Stat(snapshot, candidate); err == nil && info.Mode().IsRegular() {
		return candidate
	}
	return ""
}

func appendNew(list []string, item string) []string {
	if item == "" || slices.Contains(list, item) {
		return list
	}
	return append(list, item)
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
