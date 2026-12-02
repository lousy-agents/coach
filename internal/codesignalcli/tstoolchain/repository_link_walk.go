package tstoolchain

import (
	"io/fs"
	"os"
	"path/filepath"
)

// linkLeavingRepository is the first path at or under dir that is, or contains, a link that leads outside the repository, or
// "" when none does. A directory that is itself a link is resolved first and its target walked, because a walk does not enter
// a root that is a link; the walk then asks where each link under it leads and does not follow one. A link that points nowhere
// reads nothing, so it is not one that leaves.
func linkLeavingRepository(repoReal, dir string) string {
	resolved, err := filepath.EvalSymlinks(dir)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil || !withinRealPath(repoReal, resolved) {
		return dir
	}
	offender := ""
	seen := 0
	_ = filepath.WalkDir(resolved, func(path string, entry fs.DirEntry, err error) error {
		seen++
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil || seen > maxContainmentEntries {
			offender = path
			return fs.SkipAll
		}
		if entry.Type()&fs.ModeSymlink != 0 && !withinRealPath(repoReal, path) {
			offender = path
			return fs.SkipAll
		}
		return nil
	})
	return offender
}
