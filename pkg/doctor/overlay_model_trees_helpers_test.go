package doctor_test

import (
	"io/fs"
	"maps"
	"path"
	"strings"
	"testing/fstest"
)

// withFolders returns tree with an entry for each folder, so that one stays when its last file is deleted.
func withFolders(tree fstest.MapFS) fstest.MapFS {
	whole := maps.Clone(tree)
	for name := range tree {
		addFoldersAbove(whole, name)
	}
	return whole
}

// withoutOddLinks leaves only the links that lead straight to a path beside or above none of their own folders, since
// fstest.MapFS follows a link to the root otherwise than a disk does, and never ends in some that go in circles.
func withoutOddLinks(tree fstest.MapFS) fstest.MapFS {
	kept := maps.Clone(tree)
	maps.DeleteFunc(kept, func(name string, entry *fstest.MapFile) bool {
		return entry.Mode&fs.ModeSymlink != 0 && !leadsStraight(tree, name)
	})
	return kept
}

func leadsStraight(tree fstest.MapFS, name string) bool {
	target := path.Join(path.Dir(name), string(tree[name].Data))
	return realIn(tree, target) == target && realIn(tree, path.Dir(name)) == path.Dir(name) && target != "." && !strings.HasPrefix(name, target+"/")
}

func addFoldersAbove(tree fstest.MapFS, name string) {
	for at := path.Dir(name); at != "."; at = path.Dir(at) {
		if _, found := tree[at]; !found {
			tree[at] = &fstest.MapFile{Mode: fs.ModeDir | 0o755}
		}
	}
}
