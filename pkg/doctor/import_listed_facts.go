package doctor

// listedFact returns what the listing of real's folder says about real, for an FS that cannot read symbolic links,
// where looking at a path the walk did not list must not follow a link the way fs.Stat would. Each folder is listed at
// most once.
func (w *walker) listedFact(real string) (pathFact, bool) {
	dir := "."
	if cut := lastSlash(real); cut >= 0 {
		dir = real[:cut]
	}
	reason, listed := w.importListings[dir]
	if !listed {
		var ok bool
		if reason, ok = w.listForImports(dir); !ok {
			return pathFact{}, false
		}
	}
	if fact, found := w.knownFact(real); found {
		return fact, true
	}
	if reason != "" {
		return pathFact{reason: reason}, true
	}
	return pathFact{reason: ReasonNotExist}, true
}

func (w *walker) isKnown(real string) bool {
	_, found := w.knownFact(real)
	return found
}

// listForImports lists dir once and notes the type of each entry the walk did not already know, returning the reason
// the listing failed, if it did.
func (w *walker) listForImports(dir string) (NoticeReason, bool) {
	var entries []listedEntry
	var err error
	if !w.fsCall(func() { entries, _, err = readListing(w.fsys, dir) }) {
		return "", false
	}
	var reason NoticeReason
	if err != nil {
		reason = fileErrorReason(err)
	}
	w.importListings[dir] = reason
	for _, entry := range entries {
		if name := joinRepoPath(dir, entry.name); !w.isKnown(name) {
			w.known[name] = pathFact{mode: entry.mode}
		}
	}
	return reason, true
}
