package projectmodel

import (
	"io/fs"
	"path"
)

// symlinkReporter is the part of a snapshot that says which entries the revision records as symbolic links. A snapshot
// without it is read as it is.
type symlinkReporter interface {
	IsSymlink(name string) bool
}

// linkRefusingFS hides every entry the snapshot records as a symbolic link, and every path under one, so a config is never
// read through a link: the git tree holds only a link's text, and following it could reach outside the revision. Each path
// refused is recorded, so the caller can say which link a config's resolution ran into.
type linkRefusingFS struct {
	snapshot fs.FS
	links    symlinkReporter
	refused  *[]string
	// hiddenConfigs are the tsconfig files a directory listing left out because they are links.
	hiddenConfigs *map[string]bool
}

// refuseSymlinks returns snapshot unchanged when it cannot say which of its entries are links.
func refuseSymlinks(snapshot fs.FS) (fs.FS, bool) {
	links, ok := snapshot.(symlinkReporter)
	if !ok {
		return snapshot, false
	}
	return linkRefusingFS{snapshot: snapshot, links: links, refused: new([]string), hiddenConfigs: &map[string]bool{}}, true
}

func (l linkRefusingFS) throughLink(name string) bool {
	for current := path.Clean(name); current != "." && current != "/"; current = path.Dir(current) {
		if l.links.IsSymlink(current) {
			return true
		}
	}
	return false
}

func (l linkRefusingFS) Open(name string) (fs.File, error) {
	if l.throughLink(name) {
		*l.refused = append(*l.refused, path.Clean(name))
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return l.snapshot.Open(name)
}

func (l linkRefusingFS) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(l.snapshot, name)
	if err != nil {
		return nil, err
	}
	kept := entries[:0:0]
	for _, entry := range entries {
		entryPath := path.Join(name, entry.Name())
		if !l.links.IsSymlink(entryPath) {
			kept = append(kept, entry)
		} else if isTSConfigBasename(entry.Name()) {
			(*l.hiddenConfigs)[entryPath] = true
		}
	}
	return kept, nil
}
