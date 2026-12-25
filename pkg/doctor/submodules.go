package doctor

import (
	"io/fs"
	"path"
)

const submodulesFileName = ".gitmodules"

// submodulePaths holds the folders .gitmodules names, and known is false when the file could not be read.
type submodulePaths struct {
	folders map[string]bool
	// longest is the length of the longest of folders.
	longest int
	known   bool
}

// inSubmodule reports whether target is a folder .gitmodules names or lies below one. It reads the file the first time
// a target is missing, and reports true when it cannot be read, which its notice says. It costs one step for each folder
// above target, however many .gitmodules names (review round 1, M3).
func (w *walker) inSubmodule(target string) bool {
	if w.references.submodules == nil {
		read := w.readSubmodules()
		w.references.submodules = &read
	}
	modules := w.references.submodules
	for start := 0; modules.known && start <= len(target); {
		end := segmentEnd(target, start)
		if end > modules.longest || !w.tick() {
			return false
		}
		if modules.folders[target[:end]] {
			return true
		}
		start = end + 1
	}
	return !modules.known
}

// readSubmodules reads the root's .gitmodules, whatever the ignore rules say of it, as git does. Git refuses to follow
// one that is a symbolic link, so it applies nothing, with the notice a .gitignore that is one gets.
func (w *walker) readSubmodules() submodulePaths {
	fact, ok := w.lookUp(submodulesFileName)
	switch {
	case !ok:
		return submodulePaths{}
	case fact.reason != "" && fact.reason != ReasonNotExist:
		return w.unusableSubmodules(NoticeUnreadableFile, reasonDetail(fact.reason))
	case fact.mode.Type() == fs.ModeSymlink:
		w.noticeImportTarget(submodulesFileName, newNotice(NoticeIgnoreFileNotApplied, submodulesFileName, reasonDetail(ReasonSymlink)))
		return submodulePaths{known: true}
	case fact.reason == ReasonNotExist, !fact.mode.IsRegular():
		return submodulePaths{known: true}
	}
	var content []byte
	var err error
	if !w.fsCall(func() { content, err = readAtMost(w.fsys, submodulesFileName, w.limits.MaxFileBytes, w.contextLive) }) || !w.chargeRead(len(content)) {
		return submodulePaths{}
	}
	switch {
	case err != nil:
		return w.unusableSubmodules(NoticeUnreadableFile, reasonDetail(fileErrorReason(err)))
	case int64(len(content)) > w.limits.MaxFileBytes:
		return w.unusableSubmodules(NoticeLimitReached, NoticeDetail{Limit: "max_file_bytes", Value: w.limits.MaxFileBytes})
	}
	meter := workMeter{tick: w.tick}
	return submodulesIn(string(withoutBOM(content)), meter.charge)
}

func (w *walker) unusableSubmodules(code NoticeCode, detail NoticeDetail) submodulePaths {
	w.noticeImportTarget(submodulesFileName, newNotice(code, submodulesFileName, detail))
	return submodulePaths{}
}

// submodulesIn returns the path of each submodule section in text, a .gitmodules file. It calls charge with the bytes it
// reads, and stops when charge returns false.
func submodulesIn(text string, charge func(int) bool) submodulePaths {
	modules := submodulePaths{folders: map[string]bool{}, known: true}
	for _, value := range gitConfigValues(text, "submodule", "path", charge) {
		folder := path.Clean(value)
		modules.folders[folder] = true
		modules.longest = max(modules.longest, len(folder))
	}
	return modules
}
