package codesignalcli

import (
	"io/fs"
	"path"
	"strings"
)

// tsconfigPaths are the files named tsconfig*.json in snapshot outside node_modules, the starting points of the sidecar's
// extends walk.
func tsconfigPaths(snapshot fs.FS) []string {
	var paths []string
	_ = fs.WalkDir(snapshot, ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return nil
		case entry.IsDir() && entry.Name() == "node_modules":
			return fs.SkipDir
		case !entry.IsDir() && strings.HasPrefix(path.Base(name), "tsconfig") && strings.HasSuffix(name, ".json"):
			paths = append(paths, name)
		}
		return nil
	})
	return paths
}
