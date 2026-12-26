package doctor

// stopsWalk reports a notice at which the walk stopped: every folder it had not finished listing, the one the notice
// names and each above it, may hold a name the walk never saw (review round 2, R2-M1).
func stopsWalk(notice Notice) bool {
	if notice.Code != NoticeLimitReached {
		return false
	}
	switch notice.Detail.Limit {
	case "max_entries", "max_ignore_bytes", "max_link_copies":
		return true
	}
	return false
}

// cutUpward marks path's folder, path itself when it is one, and every folder above it as cut.
func (c claudeLoads) cutUpward(path string) {
	for dir := path; ; dir = folderOf(dir) {
		c.cut[dir] = true
		if dir == "." {
			return
		}
	}
}

// hidesText reports a notice of something the run cannot read, so that it may hold text an agent loads. A link that leads
// nowhere holds none.
func hidesText(notice Notice) bool {
	switch notice.Code {
	case NoticeSymlinkUnresolved:
		return !isDangling(notice.Detail.Reason)
	case NoticeSymlinkOutsideRoot, NoticeUnreadableFile, NoticeSymlinkCycle:
		return true
	}
	return false
}
