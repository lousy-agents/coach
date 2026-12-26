package doctor

import (
	"slices"
	"strings"
)

// noticeReadThoughIgnored says that the run read the file at path, which an ignore rule leaves out and an agent loads: on
// the notice the walk gave for the path, or on a new one where it gave one only for a folder above.
func (w *walker) noticeReadThoughIgnored(path string) {
	if w.ignoredLoads.noticeAt == nil {
		w.ignoredLoads.noticeAt = placesOf(w.notices, NoticeIgnoredAgentFile)
	}
	if i, given := w.ignoredLoads.noticeAt[path]; given {
		w.notices[i].Detail.HarnessLoads = true
		return
	}
	w.notice(NoticeIgnoredAgentFile, path, NoticeDetail{HarnessLoads: true})
}

// placesOf returns where the notice with code for each path stands among notices.
func placesOf(notices []Notice, code NoticeCode) map[string]int {
	places := map[string]int{}
	for i, given := range notices {
		if given.Code == code {
			places[given.Path] = i
		}
	}
	return places
}

// hasNotice reports whether the walk gave a notice with code at path.
func (w *walker) hasNotice(code NoticeCode, path string) bool {
	return slices.ContainsFunc(w.noticesAt(path), func(given Notice) bool { return given.Code == code })
}

// isAdmitted reports whether the walk admitted a file at path.
func (w *walker) isAdmitted(path string) bool {
	_, found := slices.BinarySearchFunc(w.classification().sorted, path, func(file walkedFile, path string) int {
		return strings.Compare(file.path, path)
	})
	return found
}
