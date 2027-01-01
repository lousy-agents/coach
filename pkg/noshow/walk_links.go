package noshow

// dirLink is a link to a directory inside the tree the walk met at its own path: where it sits and is read, how deep,
// and the real directory it leads to.
type dirLink struct {
	path   string
	real   string
	depth  int
	target string
	// ignore holds the ignore frames of the folder the link sits in.
	ignore ignoreFrames
}

// walkLink follows a symbolic link the walk met at path. A link whose name the spec skips is skipped before it is
// resolved, as a directory of that name would be. A target outside the tree is never read; a file inside is admitted
// at the link's path; a directory inside is recorded, and its files are admitted at the link's path after the walk,
// so no real directory is listed twice.
func (w *walker) walkLink(dir walkDir, name, path, real string) {
	switch {
	case w.skipped(dir.path, name):
		return
	case w.links == nil:
		w.notice(NoticeSymlinkUnresolved, path, reasonDetail(ReasonNoLinkFacts))
		return
	}
	target, ok := w.resolve(real)
	switch {
	case !ok:
		return
	case target.outside != "":
		w.outsideLink(path, target.outside)
	case target.reason != "":
		w.unresolvedLink(path, real, target.reason)
	case target.mode.IsDir():
		w.linkToDirectory(dir, path, real, target.real)
	case target.mode.IsRegular():
		w.admit(path, target.real)
	default:
		w.specialFile(path, target.mode)
	}
}

// linkToDirectory records a link to a directory, whose files are copied to the link's path after the walk. A link to
// the directory that holds it, or to one above, would never end, and what a harness would load behind it it also
// loads by a shorter path, so it is only reported (symlink-cycle).
func (w *walker) linkToDirectory(dir walkDir, path, real, target string) {
	if onChain([]string{dir.real}, target) {
		w.recordCycle(real, path)
		return
	}
	if !w.tooDeep(dir, path) {
		w.dirLinks = append(w.dirLinks, dirLink{path: path, real: real, depth: dir.depth + 1, target: target, ignore: dir.ignore})
	}
}

// unresolvedLink records a link the walk could not follow. A missing target or a loop leaves a check undecided only
// where a harness would load something: at an agent file's path, or a directory above a catalog path, such as a
// dangling .claude link. Anywhere else no check applies, so the link is only reported. Any other reason, such as a
// link text the FS could not read, leaves the walk unsure what is there, wherever it is.
func (w *walker) unresolvedLink(path, real string, reason NoticeReason) {
	dangling := reason == ReasonNotExist || reason == ReasonLoop
	if !dangling || w.spec.mayHoldAgentFiles(path, shapeLink) {
		if dangling {
			w.noteDead(real, path)
		}
		w.notice(NoticeSymlinkUnresolved, path, reasonDetail(reason))
		return
	}
	w.notice(NoticeSymlinkDangling, path, reasonDetail(reason))
}
