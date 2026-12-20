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
// fs.StatFS. A FileInfo it hands out has no Sys and a zero ModTime, so it holds no owner and no local time. Every error it, or a file it opened, returns is a *fs.PathError naming the path as the caller gave it,
// relative to the directory, so no error carries the directory's host path; errors.Is still finds fs.ErrNotExist,
// fs.ErrPermission, fs.ErrExist, fs.ErrInvalid and fs.ErrClosed in it, and a file's Read returns io.EOF as is. Call Close to release the directory. Only a value Open returned can read; any other refuses every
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
	opened, err := f.fsys.Open(name)
	if err != nil {
		return nil, pathError("open", name, err)
	}
	return wrapFile(opened, name), nil
}

// ReadFile implements fs.ReadFileFS.
func (f *FS) ReadFile(name string) ([]byte, error) {
	if err := f.opened("readfile", name); err != nil {
		return nil, err
	}
	data, err := fs.ReadFile(f.fsys, name)
	return data, pathError("readfile", name, err)
}

// ReadDir implements fs.ReadDirFS.
func (f *FS) ReadDir(name string) ([]fs.DirEntry, error) {
	if err := f.opened("readdir", name); err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(f.fsys, name)
	return wrapEntries(entries), pathError("readdir", name, err)
}

// Stat implements fs.StatFS.
func (f *FS) Stat(name string) (fs.FileInfo, error) {
	if err := f.opened("stat", name); err != nil {
		return nil, err
	}
	info, err := fs.Stat(f.fsys, name)
	return wrapInfo(info), pathError("stat", name, err)
}

// ReadLink implements fs.ReadLinkFS: it returns a link's target text without following it, in the form doctor reads
// literally. Text that names a place by its host path, such as /home/me/x or, on Windows, C:\x, is returned as "/",
// so no host path leaves osfs; on Windows a relative text's "\" becomes "/".
func (f *FS) ReadLink(name string) (string, error) {
	if err := f.opened("readlink", name); err != nil {
		return "", err
	}
	target, err := fs.ReadLink(f.fsys, name)
	if err != nil {
		return "", pathError("readlink", name, err)
	}
	return hostLinkText(target), nil
}

// Lstat implements fs.ReadLinkFS: it describes a link itself, not its target.
func (f *FS) Lstat(name string) (fs.FileInfo, error) {
	if err := f.opened("lstat", name); err != nil {
		return nil, err
	}
	info, err := fs.Lstat(f.fsys, name)
	return wrapInfo(info), pathError("lstat", name, err)
}

// Close releases the directory. Opening or reading a path after Close fails; a file opened before Close keeps
// reading until it is closed, as os.Root documents. Closing a value Open did not return does nothing.
func (f *FS) Close() error {
	if f == nil || f.root == nil {
		return nil
	}
	return f.root.Close()
}
