package sourcescope

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
)

// snapshotTSConfigPaths is every file named exactly tsconfig.json in the snapshot that stays inside it, in sorted path
// order, leaving out node_modules and directories whose names start with a dot, as the project analysis does.
func snapshotTSConfigPaths(snapshotRoot string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(snapshotRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		skip, config := classifyWalkEntry(snapshotRoot, path, entry)
		if skip {
			return filepath.SkipDir
		}
		if config != "" {
			paths = append(paths, config)
		}
		return nil
	})
	sort.Strings(paths)
	return paths, err
}

// classifyWalkEntry says whether to skip the directory entry names, or which config file it is, symlink-resolved.
func classifyWalkEntry(snapshotRoot, path string, entry fs.DirEntry) (skipDirectory bool, config string) {
	if entry.IsDir() {
		return path != snapshotRoot && (entry.Name() == "node_modules" || strings.HasPrefix(entry.Name(), ".")), ""
	}
	if entry.Name() != "tsconfig.json" {
		return false, ""
	}
	resolved, _ := withinSnapshot(snapshotRoot, path)
	return false, resolved
}
