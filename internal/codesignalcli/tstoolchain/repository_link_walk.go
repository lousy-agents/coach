package tstoolchain

import (
	"io/fs"
	"os"
	"path/filepath"
)

// linkLeavingRepository is the first part at or under dir that is, or contains, a link that leads outside the repository, or
// that cannot be walked, and none when there is not one. A directory that is itself a link is resolved first and its target
// walked, because a walk does not enter a root that is a link. Every link under it is asked where it leads, and a link to a
// directory inside the repository has that directory walked too, once, so what the compiler loads through a link is judged by
// where it really is. A link that points nowhere reads nothing, so it is not one that leaves. A tree past the entry limit is
// refused whole, and named by dir.
func linkLeavingRepository(repoReal, dir string) containmentFinding {
	resolved, err := filepath.EvalSymlinks(dir)
	switch {
	case os.IsNotExist(err):
		return containmentFinding{}
	case err != nil:
		return unreadablePart.at(dir)
	case !withinRealPath(repoReal, resolved):
		return leavesRepository.at(dir)
	}
	walk := &linkWalk{repoReal: repoReal, visited: map[string]bool{}}
	finding := walk.findingUnder(resolved)
	if finding.cause == tooManyFiles.cause {
		return finding.at(dir)
	}
	return finding
}

// linkWalk is one walk of a compiler's files. Its entry count spans every directory it enters, so the limit bounds the whole.
type linkWalk struct {
	repoReal string
	visited  map[string]bool
	seen     int
}

func (w *linkWalk) findingUnder(dir string) containmentFinding {
	w.visited[dir] = true
	var finding containmentFinding
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		finding = w.judge(path, entry, err)
		if finding.found() {
			return fs.SkipAll
		}
		return nil
	})
	return finding
}

func (w *linkWalk) judge(path string, entry fs.DirEntry, err error) containmentFinding {
	w.seen++
	switch {
	case os.IsNotExist(err):
		return containmentFinding{}
	case w.seen > maxContainmentEntries:
		return tooManyFiles.at(path)
	case err != nil:
		return unreadablePart.at(path)
	case entry.Type()&fs.ModeSymlink == 0:
		return containmentFinding{}
	}
	return w.judgeLink(path)
}

func (w *linkWalk) judgeLink(path string) containmentFinding {
	target, err := filepath.EvalSymlinks(path)
	switch {
	case os.IsNotExist(err):
		return containmentFinding{}
	case err != nil:
		return unreadablePart.at(path)
	case !withinRealPath(w.repoReal, target):
		return leavesRepository.at(path)
	}
	info, err := os.Stat(target)
	if err != nil || !info.IsDir() || w.visited[target] {
		return containmentFinding{}
	}
	return w.findingUnder(target)
}
