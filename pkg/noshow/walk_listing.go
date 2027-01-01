package noshow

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
	// offeredBelow says that the folders in it have been offered to the readers.
	offeredBelow bool
	// ignoreFile is what a reader read of the .gitignore in it, until the walk uses that.
	ignoreFile *ignoreRead
}

// lookDir lists the real directory real once, in byte order of names, and keeps the listing, so link resolution need
// not ask about its entries again (knownFact). It reports false when the walk must stop.
func (w *walker) lookDir(real string) (*realDir, bool) {
	if d, found := w.dirs[real]; found {
		return d, true
	}
	d := &realDir{}
	var malformed bool
	if !w.fsCall(func() { malformed = w.fillListing(d, real) }) {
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
	return d, true
}

// fillListing puts into d what the readers listed ahead for real, or else lists it, and reports whether the listing is
// malformed. A panic of the FS in a reader happens here again, for fsCall to end the run as for any other.
func (w *walker) fillListing(d *realDir, real string) (malformed bool) {
	listing, listed := w.ahead.take(real)
	switch {
	case listing.panicked:
		panic(errFSPanicked)
	case listed:
		d.entries, d.err, d.offeredBelow, d.ignoreFile = listing.entries, listing.err, listing.offeredBelow, listing.ignoreFile
		return listing.malformed
	}
	d.entries, malformed, d.err = readListing(w.fsys, real)
	return malformed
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
