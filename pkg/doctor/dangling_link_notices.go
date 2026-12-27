package doctor

import "slices"

// excuseDangling makes the notices of links that lead to nothing at paths leave the run complete.
func (w *walker) excuseDangling(paths []string) {
	slices.Sort(paths)
	for i, given := range w.notices {
		if given.Code != NoticeSymlinkUnresolved || !isDangling(given.Detail.Reason) {
			continue
		}
		if _, isDecided := slices.BinarySearch(paths, given.Path); isDecided {
			w.notices[i] = newNotice(NoticeSymlinkDangling, given.Path, reasonDetail(given.Detail.Reason))
		}
	}
}
