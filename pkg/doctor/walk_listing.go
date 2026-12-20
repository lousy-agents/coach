package doctor

import (
	"io/fs"
)

// realDir is one listing of a real directory, kept for the rest of the run: the walk lists a directory once, whether
// it walks it at its own path, copies it through a link, or looks below it for agent files.
type realDir struct {
	entries []listedEntry
	// err is why the listing failed; it never reaches a report, only its kind does.
	err error
	// malformed marks a listing with a name that is not one path segment, or a name twice.
	malformed bool
	// walked marks a directory the walk listed at its own path, where its notices were reported and its entries
	// counted; copied marks one a copy reached already. A directory that is neither gets its notices at the first path
	// a copy reaches it at.
	walked, copied bool
}

// lookDir lists the real directory real once, in byte order of names, records each entry's type so link resolution
// need not ask again, and keeps the listing. It reports false when the walk must stop.
func (w *walker) lookDir(real string) (*realDir, bool) {
	if d, found := w.dirs[real]; found {
		return d, true
	}
	d := &realDir{}
	var malformed bool
	if !w.fsCall(func() { d.entries, malformed, d.err = readListing(w.fsys, real) }) {
		return nil, false
	}
	var repeated bool
	d.entries, repeated = withoutRepeatedNames(d.entries)
	d.malformed = malformed || repeated
	w.dirs[real] = d
	if d.err != nil {
		d.entries = nil
		return d, true
	}
	w.known[real] = pathFact{mode: fs.ModeDir}
	for _, entry := range d.entries {
		w.known[joinRepoPath(real, entry.name)] = pathFact{mode: entry.mode}
	}
	return d, true
}

// listDirectory lists dir at its own path. A listing that cannot be read, or that names an entry twice or by a name
// that is not one path segment, gets an unreadable-directory notice; a name listed twice is refused in every copy, so
// which copy survives can never depend on the order the FS gave (DR-3).
func (w *walker) listDirectory(dir walkDir) ([]listedEntry, bool) {
	d, ok := w.lookDir(dir.real)
	if !ok {
		return nil, false
	}
	d.walked = true
	if d.err != nil {
		w.unreadableDirectory(dir.path, d.err)
		return nil, false
	}
	if d.malformed {
		w.notice(NoticeUnreadableDirectory, dir.path, reasonDetail(ReasonInvalid))
	}
	return d.entries, true
}
