package conformance

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing/fstest"
)

// stageMapFS builds the case's tree in memory: repo/'s files and each declared link. outside/ is not part of the
// scan root, so it is not there; a link into it cannot be followed, as on disk under osfs.
func stageMapFS(c loadedCase) fstest.MapFS {
	fsys := fstest.MapFS{}
	for rel, data := range c.repo.files {
		fsys[rel] = &fstest.MapFile{Data: data, Mode: 0o644}
	}
	for _, link := range c.spec.Links {
		fsys[link.Path] = &fstest.MapFile{Data: []byte(link.Target), Mode: fs.ModeSymlink | 0o777}
	}
	return fsys
}

// canCreateSymlinks probes whether this platform and user can create a symbolic link, in a folder it makes under
// parent and removes. It returns an error when it cannot make that folder, which says nothing about links.
func canCreateSymlinks(parent string) (bool, error) {
	probe, err := os.MkdirTemp(parent, "symlink-probe-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(probe)
	return os.Symlink("target", filepath.Join(probe, "link")) == nil, nil
}
