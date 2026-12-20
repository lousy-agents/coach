package doctor

import (
	"maps"
	"slices"
)

// recordCycle notes that the link at real closes a cycle when reached at path. Each link gets one symlink-cycle
// notice, at the first of its paths in byte order, however many paths reach it (consensus panel Q15).
func (w *walker) recordCycle(real, path string) {
	if first, found := w.copies.cycles[real]; !found || path < first {
		w.copies.cycles[real] = path
	}
}

// reportCycles reports each cycle once, in byte order of the paths, after the walk and the copies have met every
// path they reach.
func (w *walker) reportCycles() {
	paths := slices.Sorted(maps.Values(w.copies.cycles))
	for _, path := range paths {
		w.notice(NoticeSymlinkCycle, path, NoticeDetail{})
	}
}
