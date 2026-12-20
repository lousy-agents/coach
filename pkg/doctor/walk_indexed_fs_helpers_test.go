package doctor_test

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing/fstest"
	"time"
)

// indexedFS answers listings and Lstat from an index built once, so a spec of the walk's cost measures the walk, not
// fstest.MapFS, which scans every key to list a directory it synthesizes.
type indexedFS struct {
	tree  fstest.MapFS
	infos map[string]indexedInfo
	dirs  map[string][]fs.DirEntry
}

type indexedInfo struct {
	name string
	mode fs.FileMode
	size int64
}

func (i indexedInfo) Name() string      { return i.name }
func (i indexedInfo) Size() int64       { return i.size }
func (i indexedInfo) Mode() fs.FileMode { return i.mode }
func (indexedInfo) ModTime() time.Time  { return time.Time{} }
func (i indexedInfo) IsDir() bool       { return i.mode.IsDir() }
func (indexedInfo) Sys() any            { return nil }

func newIndexedFS(tree fstest.MapFS) *indexedFS {
	index := &indexedFS{tree: tree, infos: map[string]indexedInfo{".": {name: ".", mode: fs.ModeDir}}, dirs: map[string][]fs.DirEntry{}}
	for name, file := range tree {
		index.add(name, indexedInfo{name: path.Base(name), mode: file.Mode, size: int64(len(file.Data))})
	}
	for dir := range index.dirs {
		slices.SortFunc(index.dirs[dir], func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	}
	return index
}

func (x *indexedFS) add(name string, info indexedInfo) {
	if _, found := x.infos[name]; found {
		return
	}
	x.infos[name] = info
	parent := path.Dir(name)
	x.dirs[parent] = append(x.dirs[parent], fs.FileInfoToDirEntry(info))
	if parent != "." {
		x.add(parent, indexedInfo{name: path.Base(parent), mode: fs.ModeDir})
	}
}

func (x *indexedFS) Open(name string) (fs.File, error) { return x.tree.Open(name) }

func (x *indexedFS) ReadDir(name string) ([]fs.DirEntry, error) {
	info, found := x.infos[name]
	switch {
	case !found:
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	case !info.mode.IsDir():
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrInvalid}
	}
	return slices.Clone(x.dirs[name]), nil
}

func (x *indexedFS) Lstat(name string) (fs.FileInfo, error) {
	if info, found := x.infos[name]; found {
		return info, nil
	}
	return nil, &fs.PathError{Op: "lstat", Path: name, Err: fs.ErrNotExist}
}

func (x *indexedFS) ReadLink(name string) (string, error) { return x.tree.ReadLink(name) }
