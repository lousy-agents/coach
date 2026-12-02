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

// linkRefusingFS refuses every entry the snapshot records as a symbolic link, and every path under one, so a config's
// extends is never resolved through a link: the git tree holds only a link's text, and following it could reach outside
// the revision. Each path refused is recorded, so the caller can say which link a resolution ran into.
type linkRefusingFS struct {
	snapshot fs.FS
	links    symlinkReporter
	refused  *[]string
}

// refuseSymlinks returns snapshot unchanged when it cannot say which of its entries are links.
func refuseSymlinks(snapshot fs.FS) fs.FS {
	links, ok := snapshot.(symlinkReporter)
	if !ok {
		return snapshot
	}
	return linkRefusingFS{snapshot: snapshot, links: links, refused: new([]string)}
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
