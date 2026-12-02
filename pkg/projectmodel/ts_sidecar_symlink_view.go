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
// the revision. Each refusal is recorded, so the caller can say which link a resolution ran into.
type linkRefusingFS struct {
	snapshot fs.FS
	links    symlinkReporter
	refused  *[]refusedPath
}

// refusedPath is a path a resolution asked for and the link that refused it: the path's first element that is a symbolic
// link, which for a path under a linked directory is the directory.
type refusedPath struct {
	reached string
	link    string
}

// refuseSymlinks returns snapshot unchanged when it cannot say which of its entries are links.
func refuseSymlinks(snapshot fs.FS) fs.FS {
	links, ok := snapshot.(symlinkReporter)
	if !ok {
		return snapshot
	}
	return linkRefusingFS{snapshot: snapshot, links: links, refused: new([]refusedPath)}
}

// firstLink is the shallowest element of name that is a symbolic link, or "" when there is none.
func (l linkRefusingFS) firstLink(name string) string {
	link := ""
	for current := path.Clean(name); current != "." && current != "/"; current = path.Dir(current) {
		if l.links.IsSymlink(current) {
			link = current
		}
	}
	return link
}

func (l linkRefusingFS) Open(name string) (fs.File, error) {
	if link := l.firstLink(name); link != "" {
		*l.refused = append(*l.refused, refusedPath{reached: path.Clean(name), link: link})
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return l.snapshot.Open(name)
}
