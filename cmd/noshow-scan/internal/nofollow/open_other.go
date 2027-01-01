//go:build !unix

package nofollow

import (
	"os"
	"strings"
)

// hostRoot opens through os.Root, which keeps every open inside the folder. These systems have no open that refuses a
// link, so each segment is checked first, and a link put in place between the check and the open is followed if it
// stays inside the folder.
type hostRoot struct{ root *os.Root }

func openHostRoot(path string) (hostRoot, error) {
	root, err := os.OpenRoot(path)
	return hostRoot{root: root}, err
}

func (r hostRoot) close() error { return r.root.Close() }

func (r hostRoot) open(name string) (*os.File, error) {
	segments := strings.Split(name, "/")
	for end := range segments {
		info, err := r.root.Lstat(strings.Join(segments[:end+1], "/"))
		if err != nil {
			return nil, err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return nil, errNotRegular
		}
	}
	return r.root.Open(name)
}
