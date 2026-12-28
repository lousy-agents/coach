package noshow

// undecidedNamesAt reports a name that is not UTF-8 where an agent file could be, once per real folder, at the first
// of its paths in byte order, which is the first a copy enters.
func (w *walker) undecidedNamesAt(dir walkDir, plan *dirPlan) {
	if plan.badNamesUndecided && w.firstNotice(dir.real+"/") {
		w.notice(NoticeUnreadableDirectory, dir.path, reasonDetail(ReasonNonUTF8Name))
	}
}

// unnoticed returns plan's notices, or none once a copy has reported them all.
func (w *walker) unnoticed(plan *dirPlan) []planNotice {
	if w.copies.plansNoticed[plan] {
		w.dead.skip(plan)
		return nil
	}
	return plan.notices
}

// noticesBefore reports, at dir, the notices whose entries sort before key, and returns the rest. A copy calls it
// before each item it copies, so an entry's notice comes after the copies of every entry that sorts before it, and
// lands on the first of the entry's paths in byte order even where one of those copies leads back to its folder
// (review round 6, R6-L1).
//
// Each real entry gets at most one notice that leaves a check undecided at an agent file's path, and at most one of
// what the walk would have reported there, at the first path a copy reaches it; an agent notice at that first path
// stands in for the other (consensus panel Q15).
func (w *walker) noticesBefore(dir walkDir, plan *dirPlan, notices []planNotice, key string) []planNotice {
	for len(notices) > 0 && notices[0].entry.key < key && w.step() {
		w.copyNotice(dir, plan, notices[0])
		notices = notices[1:]
	}
	return notices
}

func (w *walker) reportNotices(dir walkDir, plan *dirPlan, notices []planNotice) {
	for _, n := range notices {
		if !w.step() {
			return
		}
		w.copyNotice(dir, plan, n)
	}
}

// copyNotice reports one of a plan's notices at its path in this copy. An entry an ignore rule skips at this path
// gets no notice here but its ignored-agent-file, if any, and the plan is marked, so a later copy, where the entry
// may not be ignored, still reports it (consensus panel round 8, Q19 point 1).
func (w *walker) copyNotice(dir walkDir, plan *dirPlan, n planNotice) {
	real := joinRepoPath(dir.real, n.entry.name)
	path := dir.path + "/" + n.entry.name
	if w.skipIgnored(dir, n.entry.name, path, shapeOfEntry(n.entry)) {
		w.copies.ignoredNotices[plan] = true
		return
	}
	if n.isDangling() {
		w.noteDead(real, path)
	}
	ordinary := w.firstNotice(ordinaryNoticeKey + real)
	switch {
	case n.agent && w.firstNotice(real):
		w.dead.noticedAt[real] = path
		w.agentNotice(path, n.entry)
	case !n.agent && ordinary:
		w.ordinaryNotice(path, real, n.entry)
	}
}

// ordinaryNoticeKey marks, in copyState.noticed, an entry that already has what the walk would have reported there.
const ordinaryNoticeKey = "ordinary:"

func (w *walker) agentNotice(path string, e orderedEntry) {
	switch e.kind {
	case entrySpecial:
		w.notice(NoticeUnreadableFile, path, reasonDetail(ReasonNotRegular))
	case entryOutside:
		w.outsideLink(path, e.target.outside)
	default:
		w.notice(NoticeSymlinkUnresolved, path, reasonDetail(e.target.reason))
	}
}

func (w *walker) firstNotice(key string) bool {
	if w.copies.noticed[key] {
		return false
	}
	w.copies.noticed[key] = true
	return true
}
