package conformance

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
)

// caseTree is a committed folder of a case, repo/ or outside/, with "/"-separated paths relative to that folder.
type caseTree struct {
	files   map[string][]byte
	folders map[string]bool
}

func newCaseTree() caseTree {
	return caseTree{files: map[string][]byte{}, folders: map[string]bool{}}
}

// addFile puts a file in the tree, and its parent folders with it.
func (t caseTree) addFile(rel string, data []byte) {
	t.files[rel] = data
	for parent := path.Dir(rel); parent != "."; parent = path.Dir(parent) {
		t.folders[parent] = true
	}
}

// readCaseTree reads a committed folder without following any link. A committed link, an empty folder (which git
// would not keep, so CI would see a different tree) and anything but a regular file or folder are errors.
func readCaseTree(root, label string) (caseTree, error) {
	tree := newCaseTree()
	err := filepath.WalkDir(root, func(diskPath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, diskPath)
		if err != nil {
			return err
		}
		return tree.add(diskPath, filepath.ToSlash(rel), label, entry)
	})
	return tree, err
}

func (t caseTree) add(diskPath, rel, label string, entry fs.DirEntry) error {
	shown := label + "/"
	if rel != "." {
		shown += rel
	}
	switch {
	case entry.Type()&fs.ModeSymlink != 0:
		return fmt.Errorf("%s is a symbolic link; declare it in case.json's links instead", shown)
	case entry.IsDir():
		return t.addFolder(diskPath, rel, shown)
	case !entry.Type().IsRegular():
		return fmt.Errorf("%s is not a regular file", shown)
	}
	data, err := os.ReadFile(diskPath)
	t.files[rel] = data
	return err
}

func (t caseTree) addFolder(diskPath, rel, shown string) error {
	entries, err := os.ReadDir(diskPath)
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("%s is an empty folder, which git does not keep", shown)
	}
	if rel != "." {
		t.folders[rel] = true
	}
	return nil
}

func (t caseTree) has(rel string) bool {
	_, isFile := t.files[rel]
	return isFile || t.folders[rel]
}
