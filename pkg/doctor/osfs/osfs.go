// Package osfs opens a directory on disk as an fs.FS for doctor, through os.Root, so that no path and no symbolic
// link leads a read outside that directory. It is the documented way to check a real checkout: os.DirFS follows a
// link wherever it points.
//
// os.Root does not stop hard links, bind mounts or /proc paths that already lead elsewhere, and it refuses an
// absolute symbolic link even when its target is inside the directory.
package osfs

import (
	"io/fs"
	"os"
)

// FS is a directory opened through os.Root. It implements fs.ReadLinkFS, fs.ReadFileFS, fs.ReadDirFS and
// fs.StatFS. Call Close to release the directory. Only a value Open returned can read; any other refuses every
// access with fs.ErrInvalid, and so does a name fs.ValidPath rejects.
type FS struct {
	root *os.Root
	fsys fs.FS
}

// Open opens dir. Every later read is confined to dir: a path or link that would leave it fails.
func Open(dir string) (*FS, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	return &FS{root: root, fsys: root.FS()}, nil
}

// opened refuses an access before it reaches the root: through a value Open did not return, or with a name that is
// not a valid fs.FS name, such as an absolute path.
func (f *FS) opened(op, name string) error {
	if f == nil || f.root == nil || !fs.ValidPath(name) {
		return &fs.PathError{Op: op, Path: name, Err: fs.ErrInvalid}
	}
	return nil
}

// Open implements fs.FS.
func (f *FS) Open(name string) (fs.File, error) {
	if err := f.opened("open", name); err != nil {
		return nil, err
	}
	return f.fsys.Open(name)
}

// ReadFile implements fs.ReadFileFS.
func (f *FS) ReadFile(name string) ([]byte, error) {
	if err := f.opened("readfile", name); err != nil {
		return nil, err
	}
	return fs.ReadFile(f.fsys, name)
}

// ReadDir implements fs.ReadDirFS.
func (f *FS) ReadDir(name string) ([]fs.DirEntry, error) {
	if err := f.opened("readdir", name); err != nil {
		return nil, err
	}
	return fs.ReadDir(f.fsys, name)
}

// Stat implements fs.StatFS.
func (f *FS) Stat(name string) (fs.FileInfo, error) {
	if err := f.opened("stat", name); err != nil {
		return nil, err
	}
	return fs.Stat(f.fsys, name)
}

// ReadLink implements fs.ReadLinkFS: it returns a link's target text without following it.
func (f *FS) ReadLink(name string) (string, error) {
	if err := f.opened("readlink", name); err != nil {
		return "", err
	}
	return fs.ReadLink(f.fsys, name)
}

// Lstat implements fs.ReadLinkFS: it describes a link itself, not its target.
func (f *FS) Lstat(name string) (fs.FileInfo, error) {
	if err := f.opened("lstat", name); err != nil {
		return nil, err
	}
	return fs.Lstat(f.fsys, name)
}

// Close releases the directory. Opening or reading a path after Close fails; a file opened before Close keeps
// reading until it is closed, as os.Root documents. Closing a value Open did not return does nothing.
func (f *FS) Close() error {
	if f == nil || f.root == nil {
		return nil
	}
	return f.root.Close()
}
