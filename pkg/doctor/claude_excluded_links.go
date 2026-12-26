package doctor

import "slices"

// excuseExcludedLinks goes through the links out of the repository again once claudeMdExcludes is known: one that it keeps
// Claude Code from loading, and that no other agent loads, hides nothing, so its notice no longer makes the run
// incomplete.
func (w *walker) excuseExcludedLinks() {
	for i, given := range w.notices {
		if !w.isExcludedLink(given) {
			continue
		}
		w.notices[i] = newNotice(given.Code, given.Path, reasonDetail(given.Detail.Reason))
		w.noticeExcluded(given.Path)
		w.excludedLinks = append(w.excludedLinks, given.Path)
	}
	if len(w.excludedLinks) > 0 {
		w.walkIncomplete = slices.ContainsFunc(w.notices[:w.walkNotices], func(notice Notice) bool { return notice.Incomplete })
	}
}

// isExcludedLink reports the notice of such a link at a path where Claude Code loads one file. One at a folder of such
// files, or that may be one, can hold names that no pattern takes in, so it is none.
func (w *walker) isExcludedLink(given Notice) bool {
	return given.Code == NoticeSymlinkOutsideRoot && isClaudeMemoryFile(given.Path) && w.isExcluded(given.Path)
}
