package doctor

import "slices"

// isBroken reports a reference none of whose readings, from any of folders, names anything a clone should hold. One
// that leads out of the tree, as an absolute or ~/ path does, or that the run cannot decide, is not broken; one it
// cannot look at gets a notice, unless something excuses it whether or not it is there (review round 1, M2).
//
// The folders are tried one by one, and each after the first counts against max_references as a reference does, so
// neither time nor memory grows with links times folders past that limit. A reference it cuts is not decided (consensus
// panel round 20, Q1).
func (w *walker) isBroken(path string, folders []referenceFolder, ref reference) bool {
	if hasScheme(ref.address(w.chargeRead)) || hasPlaceholder(ref.target) {
		return false
	}
	targets := ref.targets(w.chargeRead)
	if slices.ContainsFunc(targets, func(target referenceTarget) bool { return target.elsewhere }) {
		return false
	}
	var failure Notice
	for i, folder := range folders {
		if i > 0 && !w.countReference(path) {
			return false
		}
		search := w.searchFrom(folder, targets)
		if search.found || w.isExcused(search.missing) {
			return false
		}
		if failure.Code == "" {
			failure = search.failure
		}
	}
	if failure.Code != "" {
		w.noticeImportTarget(failure.Path, failure)
		return false
	}
	return true
}
