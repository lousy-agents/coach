package noshow

import (
	"io/fs"
	"unicode/utf8"
)

// listedEntry is a directory entry's name and type, copied once inside the guarded call that listed it, so a broken
// FS cannot panic or change its answer later.
type listedEntry struct {
	name string
	mode fs.FileMode
}

func (w *walker) walkDirectory(dir walkDir) {
	entries, ok := w.listDirectory(dir)
	if !ok {
		return
	}
	listing := w.dirs[dir.real]
	if dir.ignore, ok = w.framesInside(dir, listing); !ok {
		return
	}
	if !listing.offeredBelow {
		w.ahead.offer(dir, entries)
	}
	names := nameTally{}
	defer w.reportNames(dir, &names)
	for _, entry := range entries {
		if w.stopped || w.entryLimitReached(dir.path) {
			return
		}
		if !utf8.ValidString(entry.name) {
			names.entries = append(names.entries, entry)
			continue
		}
		path := joinRepoPath(dir.path, entry.name)
		if w.skipIgnored(dir, entry.name, path, shapeOfMode(entry.mode)) {
			continue
		}
		w.walkEntry(dir, entry, path)
	}
}

// entryLimitReached counts one more entry, or, when max_entries are already counted, ends the walk at dir with a
// notice. Entries are counted in name order, so which ones survive depends only on the tree and the limit (AC-3.3).
func (w *walker) entryLimitReached(dir string) bool {
	if w.entries >= w.limits.MaxEntries {
		w.notice(NoticeLimitReached, dir, NoticeDetail{Limit: "max_entries", Value: int64(w.limits.MaxEntries)})
		w.stopped = true
		return true
	}
	w.entries++
	return false
}

// walkEntry walks the entry of dir at path. The walk reaches every folder at its real path, where one string serves as
// both.
func (w *walker) walkEntry(dir walkDir, entry listedEntry, path string) {
	w.work++
	real := path
	if dir.real != dir.path {
		real = joinRepoPath(dir.real, entry.name)
	}
	switch mode := entry.mode; {
	case mode&fs.ModeSymlink != 0:
		w.walkLink(dir, entry.name, path, real)
	case mode.IsDir():
		w.enterDirectory(dir, entry.name, path, real)
	case mode.IsRegular():
		w.admit(path, real)
	default:
		w.specialFile(path, mode)
	}
}

// enterDirectory walks a subdirectory of parent, unless the spec skips it or it lies deeper than max_depth.
func (w *walker) enterDirectory(parent walkDir, name, path, real string) {
	switch {
	case w.skipped(parent.path, name):
		return
	case w.tooDeep(parent, path):
		return
	}
	w.walkDirectory(walkDir{path: path, real: real, depth: parent.depth + 1, ignore: parent.ignore})
}
