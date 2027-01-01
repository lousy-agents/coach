//go:build !unix

package nofollow

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// hostRoot checks each segment before it opens the file, since these systems have no open that refuses a link. A link
// put in place between the check and the open is followed.
type hostRoot struct{ path string }

func openHostRoot(path string) (hostRoot, error) {
	info, err := os.Stat(path)
	if err == nil && !info.IsDir() {
		err = errNotRegular
	}
	return hostRoot{path: path}, err
}

func (hostRoot) close() error { return nil }

func (r hostRoot) open(name string) (*os.File, error) {
	path := r.path
	var info fs.FileInfo
	var err error
	for _, segment := range strings.Split(name, "/") {
		path = filepath.Join(path, segment)
		if info, err = os.Lstat(path); err != nil {
			return nil, err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return nil, errNotRegular
		}
	}
	return os.Open(path)
}
