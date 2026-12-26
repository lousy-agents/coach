package doctor

import (
	"io/fs"
	"slices"
	"strings"
)

// lookAtIgnored finds the files at and below the entries the ignore rules left out, in path order, once the walk and
// the copies have finished. What it goes through counts against the walk's limits, and it stops at the first of them, as
// the walk does.
func (w *walker) lookAtIgnored() {
	pending := w.ignoredLoads.pending
	slices.SortStableFunc(pending, func(a, b ignoredEntry) int { return strings.Compare(a.path, b.path) })
	for _, entry := range pending {
		if w.stopped {
			return
		}
		if fact, ok := w.lookUp(entry.real); ok {
			entry.mode = fact.mode
			w.lookAtIgnoredEntry(entry)
		}
	}
}

func (w *walker) lookAtIgnoredEntry(entry ignoredEntry) {
	switch mode := entry.mode; {
	case mode&fs.ModeSymlink != 0:
		w.lookAtIgnoredLink(entry)
	case mode.IsDir():
		if !w.skipped(entry.in.dir.path, baseName(entry.path)) {
			w.lookBelowIgnored(entry, entry.real, entry.in.linked)
		}
	default:
		w.keepIgnoredFile(entry, entry.real, mode)
	}
}

// keepIgnoredFile keeps the file at the entry's path, which is read at real, when an agent loads it.
func (w *walker) keepIgnoredFile(entry ignoredEntry, real string, mode fs.FileMode) {
	switch {
	case !isLoadedByFileName(entry.path):
	case mode.IsRegular():
		w.ignoredLoads.files = append(w.ignoredLoads.files, walkedFile{path: entry.path, real: real})
	default:
		w.specialFile(entry.path, mode)
	}
}
