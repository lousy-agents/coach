package doctor

import "io/fs"

// nameTally holds, in one directory, the entries whose names are not valid UTF-8. The walk admits none of them, and
// no report ever carries their bytes: Go cannot open such a path through fs.FS, and a JSON string cannot hold it
// (decided by the consensus panel, round 4, Q14).
type nameTally struct {
	entries []listedEntry
}

// undecided reports whether any refused name in dir could hide an agent file: a directory, or a link that may lead to
// one, could hold one, and a name at an agent file's path, such as .claude/rules/\xff.md, would be one.
func (t nameTally) undecided(spec specData, dir string) bool {
	for _, entry := range t.entries {
		if mayHoldFiles(entry.mode) || spec.isAgentFile(joinRepoPath(dir, entry.name)) {
			return true
		}
	}
	return false
}

// reportNames reports the refused names in dir: an unreadable-directory notice when they leave a check undecided,
// and otherwise a name-not-utf8 notice that only counts them.
func (w *walker) reportNames(dir walkDir, t *nameTally) {
	switch {
	case len(t.entries) == 0:
		return
	case t.undecided(w.spec, dir.path):
		w.notice(NoticeUnreadableDirectory, dir.path, reasonDetail(ReasonNonUTF8Name))
		return
	}
	w.notice(NoticeNameNotUTF8, dir.path, NoticeDetail{Count: len(t.entries)})
}

// mayHoldFiles reports an entry whose name is refused that may lead to files: a directory, or a link, which the walk
// cannot resolve because fs.FS cannot open its path (review round 2, R2-M4).
func mayHoldFiles(mode fs.FileMode) bool {
	return mode.IsDir() || mode&fs.ModeSymlink != 0
}
