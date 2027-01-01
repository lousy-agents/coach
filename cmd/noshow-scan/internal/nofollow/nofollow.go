// Package nofollow is a repository on disk that follows no symbolic link and waits on no named pipe when it opens a
// file or folder. noshow resolves links itself, from their text, and then opens the path they lead to, so it loses
// nothing by this. noshow takes a link that leaves the folder's name space for one that leads outside, so ReadLink
// gives a link that only passes outside as a path inside.
package nofollow

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/cmd/noshow-scan/internal/linktarget"
	"github.com/lousy-agents/coach/pkg/noshow/osfs"
)

var (
	errNotRegular = errors.New("not a regular file or folder")
	// errRefused stands for an error whose own text could hold the host path.
	errRefused = errors.New("the file system refused the operation")
)

// FS implements fs.FS and fs.ReadLinkFS over one folder.
type FS struct {
	links *osfs.FS
	host  hostRoot
	// texts reads link text as the system wrote it, which links does not: it hides where an absolute link leads.
	texts   *os.Root
	targets linktarget.Root
}

// Open opens the folder at root, which the caller chose, so a link in root's own path is followed.
func Open(root string) (*FS, error) {
	host, err := openHostRoot(root)
	if err != nil {
		return nil, withoutHostPath("open", ".", err)
	}
	opened := &FS{host: host}
	if opened.links, err = osfs.Open(root); err == nil {
		opened.texts, err = os.OpenRoot(root)
	}
	if err == nil {
		opened.targets, err = linktarget.NewRoot(root)
	}
	if err != nil {
		_ = opened.Close()
		return nil, withoutHostPath("open", ".", err)
	}
	return opened, nil
}

// Close releases the folder.
func (f *FS) Close() error {
	var texts error
	if f.texts != nil {
		texts = f.texts.Close()
	}
	return errors.Join(f.links.Close(), texts, f.host.close())
}

// Open opens a regular file or a folder that no symbolic link leads to.
func (f *FS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	opened, err := f.host.open(name)
	if err != nil {
		return nil, withoutHostPath("open", name, err)
	}
	return &file{opened: opened, name: name}, nil
}

// ReadLink returns a link's text in the form noshow reads. A link that passes outside the folder and ends inside it
// is given as the path to where it ends.
func (f *FS) ReadLink(name string) (string, error) {
	text, err := f.links.ReadLink(name)
	if err != nil {
		return "", err
	}
	if written, err := f.texts.Readlink(filepath.FromSlash(name)); err == nil {
		if inside, ok := f.targets.Inside(name, written); ok {
			return inside, nil
		}
	}
	return text, nil
}

// Lstat describes a link itself, not its target.
func (f *FS) Lstat(name string) (fs.FileInfo, error) { return f.links.Lstat(name) }

// file names the path the caller gave in every error, never the host's.
type file struct {
	opened *os.File
	name   string
}

func (f *file) Read(b []byte) (int, error) {
	n, err := f.opened.Read(b)
	if err == io.EOF {
		return n, io.EOF
	}
	return n, withoutHostPath("read", f.name, err)
}

func (f *file) Stat() (fs.FileInfo, error) {
	info, err := f.opened.Stat()
	return info, withoutHostPath("stat", f.name, err)
}

func (f *file) ReadDir(n int) ([]fs.DirEntry, error) {
	entries, err := f.opened.ReadDir(n)
	if err == io.EOF {
		return entries, io.EOF
	}
	return entries, withoutHostPath("readdir", f.name, err)
}

func (f *file) Close() error {
	return withoutHostPath("close", f.name, f.opened.Close())
}

func withoutHostPath(op, name string, err error) error {
	if err == nil {
		return nil
	}
	kind := errRefused
	for _, known := range []error{fs.ErrNotExist, fs.ErrPermission, fs.ErrInvalid, fs.ErrClosed, errNotRegular} {
		if errors.Is(err, known) {
			kind = known
			break
		}
	}
	return &fs.PathError{Op: op, Path: name, Err: kind}
}
