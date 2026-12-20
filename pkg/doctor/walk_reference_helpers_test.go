package doctor_test

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing/fstest"
)

// referenceTree is a tree the reference walker reads: its real folders, files and links by real path, and the
// folders whose listing fails, which it reads as empty.
type referenceTree struct {
	dirs       map[string]bool
	files      map[string]bool
	links      map[string]string
	unreadable map[string]bool
}

func newReferenceTree(tree fstest.MapFS) referenceTree {
	ref := referenceTree{
		dirs: map[string]bool{".": true}, files: map[string]bool{}, links: map[string]string{}, unreadable: map[string]bool{},
	}
	for name, file := range tree {
		ref.addFolders(path.Dir(name))
		switch {
		case file.Mode&fs.ModeSymlink != 0:
			ref.links[name] = string(file.Data)
		case file.Mode.IsDir():
			ref.dirs[name] = true
		default:
			ref.files[name] = true
		}
	}
	return ref
}

func (t referenceTree) addFolders(dir string) {
	for ; dir != "."; dir = path.Dir(dir) {
		t.dirs[dir] = true
	}
}

// names lists a real folder's entries in name order.
func (t referenceTree) names(dir string) []string {
	if t.unreadable[dir] {
		return nil
	}
	names := childNames(t.dirs, dir)
	names = append(names, childNames(t.files, dir)...)
	for p := range t.links {
		names = appendChild(names, p, dir)
	}
	slices.Sort(names)
	return names
}

// keyed lists a real folder's entries in the order a copy meets them, a folder sorting as its name and "/", so a
// depth-first copy meets paths in byte order of the whole path.
func (t referenceTree) keyed(dir string) []string {
	names := t.names(dir)
	key := func(name string) string {
		if t.dirs[joinPath(dir, name)] {
			return name + "/"
		}
		return name
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(key(a), key(b)) })
	return names
}

func childNames(set map[string]bool, dir string) []string {
	var names []string
	for p := range set {
		names = appendChild(names, p, dir)
	}
	return names
}

func appendChild(names []string, p, dir string) []string {
	if p != "." && path.Dir(p) == dir {
		return append(names, path.Base(p))
	}
	return names
}

func joinPath(dir, name string) string {
	if dir == "." {
		return name
	}
	return dir + "/" + name
}
