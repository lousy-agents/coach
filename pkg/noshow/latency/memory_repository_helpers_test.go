package latency_test

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing/fstest"
)

// memoryRepository is a made repository that takes no system calls to read. fstest.MapFS looks at every one of its files
// to list a folder or to say that a name is not there, which would be most of the time of a full scan, so this one keeps
// each listing and knows each name.
type memoryRepository struct {
	files    fstest.MapFS
	infos    map[string]fs.FileInfo
	listings map[string][]fs.DirEntry
}

func (r *repository) inMemory() (*memoryRepository, error) {
	m := &memoryRepository{fstest.MapFS{}, map[string]fs.FileInfo{}, map[string][]fs.DirEntry{}}
	for folder := range r.folders {
		m.files[folder] = &fstest.MapFile{Mode: fs.ModeDir | 0o755}
	}
	for name, file := range r.files {
		m.files[name] = file
	}
	for name := range m.files {
		info, err := m.files.Lstat(name)
		if err != nil {
			return nil, err
		}
		m.infos[name] = info
		if name != "." {
			m.listings[path.Dir(name)] = append(m.listings[path.Dir(name)], fs.FileInfoToDirEntry(info))
		}
	}
	for _, entries := range m.listings {
		slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	}
	return m, nil
}

func (m *memoryRepository) Open(name string) (fs.File, error) {
	if m.infos[name] == nil {
		return nil, notThere("open", name)
	}
	return m.files.Open(name)
}

func (m *memoryRepository) ReadDir(name string) ([]fs.DirEntry, error) {
	if m.infos[name] == nil {
		return nil, notThere("readdir", name)
	}
	return slices.Clone(m.listings[name]), nil
}

func (m *memoryRepository) Lstat(name string) (fs.FileInfo, error) {
	if m.infos[name] == nil {
		return nil, notThere("lstat", name)
	}
	return m.infos[name], nil
}

func (m *memoryRepository) ReadLink(name string) (string, error) {
	if m.infos[name] == nil {
		return "", notThere("readlink", name)
	}
	return m.files.ReadLink(name)
}

func notThere(op, name string) error { return &fs.PathError{Op: op, Path: name, Err: fs.ErrNotExist} }
