package sourcescope

import (
	"path"
	"path/filepath"
)

// isRegularExtendsTarget is whether target, written from the config in dir, is a regular file reached through directories
// only. The project analysis reads the git tree, where a symlink is its link text, so a target that is a link or sits
// behind one is no config there, and source scope has to select files as if it were absent too (#1193). A target outside
// the snapshot is refused by resolveExtendedTSConfig's own containment check.
func isRegularExtendsTarget(snapshotRoot, dir, target string) bool {
	resolvedRoot, relativeDir, ok := snapshotRelativeDirectory(snapshotRoot, dir)
	if !ok {
		return false
	}
	fromDir, err := filepath.Rel(dir, target)
	if err != nil {
		return false
	}
	return isRegularPath(resolvedRoot, path.Join(relativeDir, filepath.ToSlash(fromDir)))
}
