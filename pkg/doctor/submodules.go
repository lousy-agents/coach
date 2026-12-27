package doctor

const submodulesFileName = ".gitmodules"

// submodulePaths holds what the .gitmodules files name that the run has read: the root's, and those of submodules that are
// checked out, whose own folders all lie below them.
type submodulePaths struct {
	// folders holds each folder that they name, by its path from the root, and longest is the length of the longest.
	folders map[string]bool
	longest int
	// read holds the folder of each file read, and nestedBytes counts the bytes of the paths of those that are not the root's.
	read        map[string]bool
	nestedBytes int64
	// isRootUnknown is set when the root's could not be read.
	isRootUnknown bool
}

func newSubmodulePaths() submodulePaths {
	return submodulePaths{folders: map[string]bool{}, read: map[string]bool{}}
}

// inSubmodule reports whether target is a folder .gitmodules names or lies below one, checked out or not. It reports true
// when the file cannot be read, which its notice says.
func (w *walker) inSubmodule(target string) bool {
	return w.anySubmoduleAbove(target, func(string) bool { return true }) || w.references.submodules.isRootUnknown
}

// inAbsentSubmodule reports whether target is, or lies below, a folder .gitmodules names that is empty or not there, as it is
// until someone checks the submodule out, or one that the .gitmodules of a submodule that is checked out names. It reports
// false when that cannot be told.
func (w *walker) inAbsentSubmodule(target string) bool {
	return w.anySubmoduleAbove(target, func(folder string) bool {
		if w.references.submodules.read[folder] {
			return false
		}
		if w.isEmptyOrAbsent(folder) {
			return true
		}
		w.readSubmodules(folder)
		return false
	})
}

// anySubmoduleAbove reports whether a submodule at target or above it is one that matches takes, going down from the root,
// so that matches may read what a submodule names before the folders below it are looked at. It costs one step for each
// folder above target, however many .gitmodules name it (reviews of PR 1492, M3 and M10).
func (w *walker) anySubmoduleAbove(target string, matches func(folder string) bool) bool {
	modules := &w.references.submodules
	if !modules.read["."] {
		w.readSubmodules(".")
	}
	for start := 0; start <= len(target); {
		end := segmentEnd(target, start)
		if end > modules.longest || !w.tick() {
			return false
		}
		if modules.folders[target[:end]] && matches(target[:end]) {
			return true
		}
		start = end + 1
	}
	return false
}

// isEmptyOrAbsent reports a real folder with nothing in it, or a path with nothing there. One that cannot be listed is
// neither, and gets a notice.
func (w *walker) isEmptyOrAbsent(folder string) bool {
	fact, ok := w.lookUp(folder)
	if !ok || !fact.mode.IsDir() {
		return ok && fact.reason == ReasonNotExist
	}
	listing, ok := w.lookDir(folder)
	switch {
	case !ok:
		return false
	case listing.err != nil:
		w.noticeImportTarget(folder, newNotice(NoticeUnreadableDirectory, folder, reasonDetail(fileErrorReason(listing.err))))
		return false
	}
	return len(listing.entries) == 0 && !listing.malformed
}
