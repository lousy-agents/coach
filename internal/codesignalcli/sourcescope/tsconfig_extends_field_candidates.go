package sourcescope

import (
	"os"
	"path"
	"path/filepath"
	"strings"
)

// isRegularPath is whether the snapshot-relative path under root names a regular file by way of directories only. The
// project analysis reads the git tree, where a symlink is only its link text, so a link at any element of the path, not
// just the last, holds nothing it can read.
func isRegularPath(root, relative string) bool {
	current := root
	elements := strings.Split(relative, "/")
	for index, element := range elements {
		current = filepath.Join(current, element)
		info, err := os.Lstat(current)
		if err != nil {
			return false
		}
		wanted := info.IsDir()
		if index == len(elements)-1 {
			wanted = info.Mode().IsRegular()
		}
		if !wanted {
			return false
		}
	}
	return true
}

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
