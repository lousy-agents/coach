package doctor_test

import (
	"path"
	"testing/fstest"
)

// withoutBrokenFolders drops entries below a link, which a tree cannot hold as a folder, and marks folders as such.
func withoutBrokenFolders(tree fstest.MapFS) fstest.MapFS {
	for name := range tree {
		if belowNonFolder(tree, name) {
			delete(tree, name)
		}
	}
	return tree
}

func belowNonFolder(tree fstest.MapFS, name string) bool {
	for dir := path.Dir(name); dir != "."; dir = path.Dir(dir) {
		if file := tree[dir]; file != nil && !file.Mode.IsDir() {
			return true
		}
	}
	return false
}
