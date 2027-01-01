package nofollow

import (
	"errors"
	"io"
	"io/fs"
	"os"
)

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
