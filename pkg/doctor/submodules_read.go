package doctor

import (
	"io/fs"
	"path"
)

// readSubmodules reads the .gitmodules of repository, the root or a submodule, the first time a target there is missing.
func (w *walker) readSubmodules(repository string) {
	w.references.submodules.read[repository] = true
	at := joinRepoPath(repository, submodulesFileName)
	folders, known := w.submodulesIn(at)
	switch {
	case !known && repository == ".":
		w.references.submodules.isRootUnknown = true
	case !w.references.submodules.add(repository, folders, w.limits.MaxFileBytes):
		w.unusableSubmodules(at, NoticeLimitReached, NoticeDetail{Limit: "max_file_bytes", Value: w.limits.MaxFileBytes})
	}
}

// add adds the folders that the .gitmodules of repository names. It adds none and reports false when the paths of folders
// inside submodules would take more than maxBytes, since a small file far down could name many long ones.
func (s *submodulePaths) add(repository string, folders []string, maxBytes int64) bool {
	if repository != "." {
		size := s.nestedBytes
		for _, folder := range folders {
			size += int64(len(repository) + len("/") + len(folder))
		}
		if size > maxBytes {
			return false
		}
		s.nestedBytes = size
	}
	for _, folder := range folders {
		named := joinRepoPath(repository, folder)
		s.folders[named] = true
		s.longest = max(s.longest, len(named))
	}
	return true
}

// submodulesIn returns the folders that the .gitmodules at at names, and false when they are not known. It
// reads the file whatever the ignore rules say of it, as git does. Git refuses to follow one that is a symbolic link, so it
// applies nothing, with the notice a .gitignore that is one gets.
func (w *walker) submodulesIn(at string) (folders []string, known bool) {
	fact, ok := w.lookUp(at)
	switch {
	case !ok:
		return nil, false
	case fact.reason != "" && fact.reason != ReasonNotExist:
		return w.unusableSubmodules(at, NoticeUnreadableFile, reasonDetail(fact.reason))
	case fact.mode.Type() == fs.ModeSymlink:
		w.noticeImportTarget(at, newNotice(NoticeIgnoreFileNotApplied, at, reasonDetail(ReasonSymlink)))
		return nil, true
	case fact.reason == ReasonNotExist, !fact.mode.IsRegular():
		return nil, true
	}
	var content []byte
	var err error
	if !w.fsCall(func() { content, err = readAtMost(w.fsys, at, w.limits.MaxFileBytes, w.contextLive) }) || !w.chargeRead(len(content)) {
		return nil, false
	}
	switch {
	case err != nil:
		return w.unusableSubmodules(at, NoticeUnreadableFile, reasonDetail(fileErrorReason(err)))
	case int64(len(content)) > w.limits.MaxFileBytes:
		return w.unusableSubmodules(at, NoticeLimitReached, NoticeDetail{Limit: "max_file_bytes", Value: w.limits.MaxFileBytes})
	}
	meter := workMeter{tick: w.tick}
	for _, value := range gitConfigValues(string(withoutBOM(content)), "submodule", "path", meter.charge) {
		folders = append(folders, path.Clean(value))
	}
	return folders, true
}

func (w *walker) unusableSubmodules(at string, code NoticeCode, detail NoticeDetail) ([]string, bool) {
	w.noticeImportTarget(at, newNotice(code, at, detail))
	return nil, false
}
