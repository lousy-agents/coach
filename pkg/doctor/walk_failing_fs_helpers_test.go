package doctor_test

import (
	"io/fs"
)

// linkReadingFS is what a run asks of a caller's FS that can read links: fstest.MapFS, osfs and the wrappers of either.
type linkReadingFS interface {
	fs.ReadDirFS
	fs.ReadLinkFS
}

// failingPathsFS fails every access to a named path with its error, and reads every other path from the tree.
type failingPathsFS struct {
	tree    linkReadingFS
	failing map[string]error
}

// fail fails an access to name with the error keyed by the name alone, or by "op:name" for one operation only.
func (f failingPathsFS) fail(op, name string) error {
	if err, found := f.failing[op+":"+name]; found {
		return &fs.PathError{Op: op, Path: name, Err: err}
	}
	if err, found := f.failing[name]; found {
		return &fs.PathError{Op: op, Path: name, Err: err}
	}
	return nil
}

func (f failingPathsFS) Open(name string) (fs.File, error) {
	if err := f.fail("open", name); err != nil {
		return nil, err
	}
	return f.tree.Open(name)
}

func (f failingPathsFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if err := f.fail("readdir", name); err != nil {
		return nil, err
	}
	return f.tree.ReadDir(name)
}

func (f failingPathsFS) ReadLink(name string) (string, error) {
	if err := f.fail("readlink", name); err != nil {
		return "", err
	}
	return f.tree.ReadLink(name)
}

func (f failingPathsFS) Lstat(name string) (fs.FileInfo, error) {
	if err := f.fail("lstat", name); err != nil {
		return nil, err
	}
	return f.tree.Lstat(name)
}
