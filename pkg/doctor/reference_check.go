package doctor

// checkReferences checks the references of an instruction file at its first instruction path, in path order, and keeps a
// finding for each whose target is a relative path to nothing (AC-10.1). It stops the rule at max_references.
func (w *walker) checkReferences(file walkedFile) {
	if paths := w.references.paths[file.real]; len(paths) == 0 || paths[0] != file.path {
		return
	}
	references := w.references.take(file.real)
	if len(references) == 0 {
		return
	}
	folders := w.referenceFolders(file.real)
	for _, ref := range references {
		if !w.countReference(file.path) {
			return
		}
		if w.isBroken(file.path, folders, ref) && w.err == nil {
			w.references.keep(w.referenceFinding(file, ref), w.limits.MaxFindingsPerRule)
		}
	}
}

// countReference counts one look for a reference of the file at path, from one folder, as a step and against
// max_references, and reports whether the rule may go on. The look past the limit stops the rule, with one limit-reached
// notice at the file. The other checks go on.
func (w *walker) countReference(path string) bool {
	if w.references.stopped || !w.tick() {
		return false
	}
	if w.references.checked < w.limits.MaxReferences {
		w.references.checked++
		return true
	}
	w.references.stop()
	w.references.notices = append(w.references.notices,
		newNotice(NoticeLimitReached, path, NoticeDetail{Limit: "max_references", Value: int64(w.limits.MaxReferences)}))
	return false
}
