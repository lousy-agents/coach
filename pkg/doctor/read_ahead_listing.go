package doctor

// aheadListing is what readListing returned for a folder, or that the FS panicked or ended the goroutine. offeredBelow
// says that the folders in it have been offered.
type aheadListing struct {
	entries      []listedEntry
	malformed    bool
	err          error
	panicked     bool
	offeredBelow bool
	// ignoreFile is what a reader read of the folder's .gitignore, nil when it read none.
	ignoreFile *ignoreRead
}

// size is what a listed folder counts for against max_entries, itself included.
func (l aheadListing) size() int { return 1 + len(l.entries) }

// heldSize is what it counts for against aheadEntries: no more than aheadFolderEntries, or one folder with very many files
// would keep the readers waiting until the walk gets there.
func (l aheadListing) heldSize() int { return min(l.size(), aheadFolderEntries) }

// fill lists folder. An FS that ends the goroutine, as t.Fatal in a test's does, leaves the listing marked as one that
// panicked, so the walk never waits for a reader that is gone.
func (a *readAhead) fill(folder *aheadFolder) {
	folder.listing.panicked = true
	defer func() {
		a.mu.Lock()
		a.held += folder.listing.heldSize()
		a.listed += folder.listing.size()
		a.mu.Unlock()
		close(folder.done)
	}()
	folder.listing = a.list(folder.dir)
}

// list lists dir, reads its .gitignore, and offers the folders in it, unless the walk has to make sense of them first.
func (a *readAhead) list(dir walkDir) (listing aheadListing) {
	listing.panicked = true
	defer func() {
		if listing.panicked || listing.ignoreFile != nil && listing.ignoreFile.panicked {
			recover()
		}
	}()
	listing.entries, listing.malformed, listing.err = readListing(a.fsys, dir.real)
	listing.panicked = false
	if listing.err != nil || hasRepeatedName(listing.entries) {
		return listing
	}
	if rules, ok := a.readIgnore(dir, &listing); ok {
		dir.ignore = rules
		a.offer(dir, listing.entries)
		listing.offeredBelow = true
	}
	return listing
}

// take returns the listing of the folder at real, waiting for a reader that has started on it, and reports false for one
// that nobody has started on, which is then the caller's to list.
func (a *readAhead) take(real string) (aheadListing, bool) {
	if a == nil {
		return aheadListing{}, false
	}
	a.mu.Lock()
	folder := a.folders[real]
	delete(a.folders, real)
	if folder == nil || !folder.started {
		if folder != nil {
			folder.started = true
		}
		a.mu.Unlock()
		return aheadListing{}, false
	}
	a.mu.Unlock()
	<-folder.done
	a.mu.Lock()
	a.held -= folder.listing.heldSize()
	a.mu.Unlock()
	a.changed.Signal()
	return folder.listing, true
}
