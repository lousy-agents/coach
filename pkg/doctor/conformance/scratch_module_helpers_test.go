package conformance

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// moduleGoMod is coach's go.mod, relative to this package's folder, where go test runs.
const moduleGoMod = "../../../go.mod"

// testdataInModule is where testdata sits in coach's module, which is how its module zip names these files.
const testdataInModule = "pkg/doctor/conformance/testdata"

// scratchModule makes a module folder holding coach's go.mod and a copy of root at testdata's place in coach.
func scratchModule(root string) (string, error) {
	goMod, err := os.ReadFile(moduleGoMod)
	if err != nil {
		return "", err
	}
	module, err := os.MkdirTemp("", "testdata-module-")
	if err != nil {
		return "", err
	}
	err = os.WriteFile(filepath.Join(module, "go.mod"), goMod, 0o644)
	if err == nil {
		err = copyTree(root, filepath.Join(module, filepath.FromSlash(testdataInModule)))
	}
	if err != nil {
		return "", errors.Join(err, os.RemoveAll(module))
	}
	return module, nil
}

// copyTree copies files and folders, and links as links, never following one.
func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(diskPath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, diskPath)
		if err != nil {
			return err
		}
		return copyEntry(diskPath, filepath.Join(to, rel), entry)
	})
}

func copyEntry(from, to string, entry fs.DirEntry) error {
	switch {
	case entry.IsDir():
		return os.MkdirAll(to, 0o755)
	case entry.Type()&fs.ModeSymlink != 0:
		target, err := os.Readlink(from)
		if err != nil {
			return err
		}
		return os.Symlink(target, to)
	}
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}
