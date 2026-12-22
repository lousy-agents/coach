package doctor_test

import (
	"io/fs"
	"strings"
	"testing/fstest"
)

// refusedListingFS is a MapFS that refuses, with fs.ErrPermission, to open or list dir and to reach anything below
// it, as a directory whose mode gives the user no read or search permission does.
type refusedListingFS struct {
	fstest.MapFS
	dir string
}

func (r refusedListingFS) refuses(name string) bool {
	return name == r.dir || strings.HasPrefix(name, r.dir+"/")
}

func (r refusedListingFS) refusal(op, name string) error {
	return &fs.PathError{Op: op, Path: name, Err: fs.ErrPermission}
}

func (r refusedListingFS) Open(name string) (fs.File, error) {
	if r.refuses(name) {
		return nil, r.refusal("open", name)
	}
	return r.MapFS.Open(name)
}

func (r refusedListingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	if r.refuses(name) {
		return nil, r.refusal("readdir", name)
	}
	return r.MapFS.ReadDir(name)
}

func (r refusedListingFS) ReadFile(name string) ([]byte, error) {
	if r.refuses(name) {
		return nil, r.refusal("readfile", name)
	}
	return r.MapFS.ReadFile(name)
}

func (r refusedListingFS) Stat(name string) (fs.FileInfo, error) {
	if name != r.dir && r.refuses(name) {
		return nil, r.refusal("stat", name)
	}
	return r.MapFS.Stat(name)
}

func (r refusedListingFS) Lstat(name string) (fs.FileInfo, error) {
	if name != r.dir && r.refuses(name) {
		return nil, r.refusal("lstat", name)
	}
	return r.MapFS.Lstat(name)
}

func (r refusedListingFS) ReadLink(name string) (string, error) {
	if name != r.dir && r.refuses(name) {
		return "", r.refusal("readlink", name)
	}
	return r.MapFS.ReadLink(name)
}
