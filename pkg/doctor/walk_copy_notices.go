package doctor

// firstCopyListingNotice reports a folder a copy could not list, the first time a copy reaches one the walk never
// listed at its own path. One the walk listed got its notice there.
func (w *walker) firstCopyListingNotice(path string, d *realDir, first bool) {
	if first {
		w.notice(NoticeUnreadableDirectory, path, reasonDetail(fileErrorReason(d.err)))
	}
}

// firstCopyNotices reports, at the first path a copy reaches it, what the walk would have reported about a folder it
// never listed at its own path, such as one inside a skipped folder that a link leads into. What it would have
// reported about the folder's entries is reported entry by entry, by noticesBefore.
func (w *walker) firstCopyNotices(path string, d *realDir, entries []orderedEntry, plan *dirPlan) {
	if d.malformed {
		w.notice(NoticeUnreadableDirectory, path, reasonDetail(ReasonInvalid))
	}
	if bad := badNameCount(entries); bad > 0 && !plan.badNamesUndecided {
		w.notice(NoticeNameNotUTF8, path, NoticeDetail{Count: bad})
	}
}

func (w *walker) ordinaryNotice(path string, e orderedEntry) {
	switch e.kind {
	case entrySpecial:
		w.notice(NoticeSpecialFile, path, reasonDetail(specialFileKind(e.mode)))
	case entryOutside:
		w.notice(NoticeSymlinkOutsideRoot, path, reasonDetail(e.target.outside))
	case entryUnresolved:
		w.unresolvedLink(path, e.target.reason)
	}
}

func badNameCount(entries []orderedEntry) int {
	count := 0
	for _, e := range entries {
		if e.kind == entryBadName {
			count++
		}
	}
	return count
}
