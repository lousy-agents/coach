package tstoolchain

import (
	"io/fs"
	"os"
	"path/filepath"
)

// linkLeavingRepository is the first path at or under dir that is, or contains, a link that leads outside the repository, or
// "" when none does. A directory that is itself a link is resolved first and its target walked, because a walk does not enter
// a root that is a link. Every link under it is asked where it leads, and a link to a directory inside the repository has that
// directory walked too, once, so what the compiler loads through a link is judged by where it really is. A link that points
// nowhere reads nothing, so it is not one that leaves.
func linkLeavingRepository(repoReal, dir string) string {
	resolved, err := filepath.EvalSymlinks(dir)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil || !withinRealPath(repoReal, resolved) {
		return dir
	}
	walk := &linkWalk{repoReal: repoReal, visited: map[string]bool{}}
	return walk.offenderUnder(resolved)
}

// linkWalk is one walk of a compiler's files. Its entry count spans every directory it enters, so the limit bounds the whole.
type linkWalk struct {
	repoReal string
	visited  map[string]bool
	seen     int
}

func (w *linkWalk) offenderUnder(dir string) string {
	w.visited[dir] = true
	offender := ""
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		offender = w.judge(path, entry, err)
		if offender != "" {
			return fs.SkipAll
		}
		return nil
	})
	return offender
}

func (w *linkWalk) judge(path string, entry fs.DirEntry, err error) string {
	w.seen++
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil || w.seen > maxContainmentEntries {
		return path
	}
	if entry.Type()&fs.ModeSymlink == 0 {
		return ""
	}
	return w.judgeLink(path)
}

func (w *linkWalk) judgeLink(path string) string {
	target, err := filepath.EvalSymlinks(path)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil || !withinRealPath(w.repoReal, target) {
		return path
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() || w.visited[target] {
		return ""
	}
	return w.offenderUnder(target)
}
