package sourcescope

import (
	"os"
	"path"
	"path/filepath"
	"strings"
)

// pathKind is what a snapshot-relative path is, as the project analysis reads the git tree: there a symlink is only its link
// text, so nothing is read through one.
type pathKind int

const (
	// pathUnreadable is a path that is missing or goes through a link or a file where a directory is needed. The next
	// candidate is looked at, as tsc does for a name that is not there.
	pathUnreadable pathKind = iota
	pathRegular
	// pathEndsInLink is a path of plain directories whose last element is a symlink. The sidecar finds a file there, whose
	// text is the link, and stops, so nothing after it is looked at.
	pathEndsInLink
)

// classifyPath says what the snapshot-relative path under root is, by way of directories only.
func classifyPath(root, relative string) pathKind {
	current := root
	elements := strings.Split(relative, "/")
	last := len(elements) - 1
	for index, element := range elements {
		current = filepath.Join(current, element)
		info, err := os.Lstat(current)
		if err != nil {
			return pathUnreadable
		}
		if index == last {
			return lastElementKind(info)
		}
		if !info.IsDir() {
			return pathUnreadable
		}
	}
	return pathUnreadable
}

func lastElementKind(info os.FileInfo) pathKind {
	switch {
	case info.Mode().IsRegular():
		return pathRegular
	case info.Mode()&os.ModeSymlink != 0:
		return pathEndsInLink
	}
	return pathUnreadable
}

// isRegularPath is whether the snapshot-relative path under root names a regular file by way of directories only.
func isRegularPath(root, relative string) bool { return classifyPath(root, relative) == pathRegular }

// packageFieldCandidates are the files tsc 7.0.2 reads for a package.json tsconfig field, as snapshot-relative paths in
// order (the same rules as pkg/projectmodel's, which both were checked against tsc --showConfig): a name ending in ".json"
// is that file and then that name with ".json" added, any other name is that name with ".json" added, and otherwise, or
// after it, the directory's tsconfig.json; a name that ends in a slash, or that is the snapshot root, is only the
// directory. An extensionless file and an upper-case ".JSON" are not read.
func packageFieldCandidates(written, target string) []string {
	asDirectory := path.Join(target, "tsconfig.json")
	switch {
	case strings.HasSuffix(written, "/"), target == ".":
		return []string{asDirectory}
	case strings.HasSuffix(target, ".json"):
		return []string{target, target + ".json", asDirectory}
	}
	return []string{target + ".json", asDirectory}
}
