package doctor

// walkScope looks at each path of a scoped run in place of the walk, reading nothing else of the tree but what tells
// whether the walk would admit it (DR-21).
func (w *walker) walkScope() {
	if !w.hasRoot() {
		return
	}
	for _, path := range w.scope.paths {
		if w.stopped {
			break
		}
		w.lookAtNamed(path)
	}
	w.reportCycles()
}

// lookAtNamed admits the file at path, or says why the run does not check it, so that the report never reads as if it had.
func (w *walker) lookAtNamed(path string) {
	entry := w.lookFor(path)
	switch entry.state {
	case lookedFile:
		w.name(path, entry)
		w.nameBehind(path, entry.real)
		w.nameLinksTo(entry.real)
	case lookedMissing:
		w.notChecked(path, ReasonNotExist)
	case lookedSkipped:
		w.notChecked(path, ReasonSkipped)
		w.nameUnwalked(path)
	case lookedOpen:
		w.notChecked(path, ReasonNotRegular)
	case lookedIgnored:
		w.lookAtIgnoredName(path)
	case lookedCycle:
		w.nameBehind(path, "")
		w.nameThroughCycle(path)
	case lookedNoticed:
		w.nameLostLink(path)
	}
}

// lookAtIgnoredName does it for a path that git ignores, itself or by a folder above it.
func (w *walker) lookAtIgnoredName(path string) {
	w.noticeIgnoredName(path)
	w.nameUnwalked(path)
}

func (w *walker) noticeIgnoredName(path string) {
	target, ok := w.lookBehind(path)
	switch {
	case !ok:
	case target.status == EdgeMissingTarget:
		w.notChecked(path, ReasonNotExist)
	case target.status == EdgeNotRegular && target.mode.IsDir():
		w.notChecked(path, ReasonNotRegular)
	case w.spec.mayHoldAgentFiles(path, shapeFile):
		w.notice(NoticeIgnoredAgentFile, path, NoticeDetail{})
	}
}

// nameUnwalked notes the file at path, where no walk goes but an import may lead.
func (w *walker) nameUnwalked(path string) {
	if target, ok := w.lookBehind(path); ok && target.status == EdgeOK {
		w.scope.unwalked = append(w.scope.unwalked, walkedFile{path: path, real: target.real})
		w.nameBehind(path, target.real)
		w.nameLinksTo(target.real)
	}
}

// nameThroughCycle notes the file at path, below a link to a folder that the link lies in. The walk does not go there, but
// Claude Code finds the commands, skills and rules below such a link.
func (w *walker) nameThroughCycle(path string) {
	target, ok := w.lookBehind(path)
	if !ok || target.status != EdgeOK {
		w.nameLostThroughCycle(path)
		return
	}
	w.scope.reals[target.real] = true
	w.scope.unwalked = append(w.scope.unwalked, walkedFile{path: path, real: target.real})
	w.addContext(target.real)
}

// notChecked says that the run does not check path. A folder may hold files that the caller meant, so one leaves the run
// incomplete (consensus panel round 28, Q4).
func (w *walker) notChecked(path string, reason NoticeReason) {
	w.scope.missing = w.scope.missing || reason == ReasonNotExist
	w.notices = append(w.notices, newNotice(NoticePathNotChecked, path, reasonDetail(reason)))
}

// lookFor looks at what stands at path. Each path looked at counts as an entry, as in the walk.
func (w *walker) lookFor(path string) scopeEntry {
	w.scope.looked[path] = true
	if path == "." {
		return scopeEntry{state: lookedOpen}
	}
	if w.stopped || w.entryLimitReached(folderOf(path)) {
		return scopeEntry{state: lookedNoticed}
	}
	folder := w.folderFor(folderOf(path))
	if folder.state != lookedOpen {
		return scopeEntry{state: folder.state}
	}
	return w.entryIn(folder, path)
}
