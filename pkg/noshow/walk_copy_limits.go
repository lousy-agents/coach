package noshow

import (
	"slices"
	"strings"
)

// copyLimitReached counts one more folder, followed link or file a copy reaches, against max_link_copies and then
// max_entries, or, when either is used up, stops the copies with a notice at cut, the link being copied. A link to a
// folder of F files reached at L paths counts L×F, so max_link_copies keeps a small tree full of links from costing
// what a large repository does (consensus panel Q16). The walk at real paths has already finished, so every real file
// stays admitted; only paths through links are dropped.
func (w *walker) copyLimitReached(cut string) bool {
	if w.copies.count >= w.limits.MaxLinkCopies {
		w.notice(NoticeLimitReached, cut, NoticeDetail{Limit: "max_link_copies", Value: int64(w.limits.MaxLinkCopies)})
		w.stopped = true
		return true
	}
	if w.entryLimitReached(cut) {
		return true
	}
	w.copies.count++
	return false
}

// cycleLimitReached counts one more link a copy records as a cycle against max_link_copies alone, or, when it is used
// up, stops the copies with a notice at cut. Cycles do not count against max_entries, which counts what a copy
// reaches.
func (w *walker) cycleLimitReached(cut string) bool {
	if w.copies.count >= w.limits.MaxLinkCopies {
		w.notice(NoticeLimitReached, cut, NoticeDetail{Limit: "max_link_copies", Value: int64(w.limits.MaxLinkCopies)})
		w.stopped = true
		return true
	}
	w.copies.count++
	return false
}

// copyTooDeep reports a folder, or a link to one, that a copy reaches deeper than max_depth. Each real entry gets one
// such notice, at the first of its paths in byte order (consensus panel Q15).
func (w *walker) copyTooDeep(parent walkDir, path, real string) bool {
	if parent.depth < w.limits.MaxDepth {
		return false
	}
	if w.firstNotice("max_depth:" + real) {
		w.notice(NoticeLimitReached, path, NoticeDetail{Limit: "max_depth", Value: int64(w.limits.MaxDepth)})
	}
	return true
}

// onChain reports whether target is one of the real folders in chain, or a folder above one: following a link there
// would never end.
func onChain(chain []string, target string) bool {
	return target == "." || slices.ContainsFunc(chain, func(real string) bool {
		return real == target || strings.HasPrefix(real, target+"/")
	})
}

// onCopyChain reports whether target is one of the real folders a copy is already inside: following a link there
// would never end. A folder above one is not on it, because the copy reaches it by a new path, which a
// skip may have kept from the walk (review round 2, R2-L2); a link back down from there meets the chain again.
func onCopyChain(chain []string, target string) bool {
	return slices.Contains(chain, target)
}

// noteCopiesCut says that what lies behind the link at path was left out by max_link_copies, unless the run said of another
// link that the copies end there.
func (w *walker) noteCopiesCut(path string) {
	isSaid := slices.ContainsFunc(w.notices, func(given Notice) bool { return given.Detail.Limit == "max_link_copies" })
	if !isSaid {
		w.notice(NoticeLimitReached, path, NoticeDetail{Limit: "max_link_copies", Value: int64(w.limits.MaxLinkCopies)})
	}
}
