package noshow

import "path"

// outsideReasons are how an import's target leaves the tree, by its status.
var outsideReasons = map[EdgeStatus]NoticeReason{
	EdgeHome: ReasonHome, EdgeAbsolute: ReasonAbsolute, EdgePathTraversal: ReasonAboveRoot, EdgeSymlinkOutside: ReasonSymlink,
}

// noticeImportsOutside gives a notice for each import that Claude Code may load from outside the tree, where the run
// never looks, so nothing checks what it says or imports and the run is incomplete (#1462).
func (w *walker) noticeImportsOutside() {
	for _, edge := range w.imports.edges {
		if edge.mayLoadOutside(w.spec.Limits.MaxImportHops) {
			w.imports.notices = append(w.imports.notices, newNotice(NoticeImportOutsideRoot, edge.fact.From, NoticeDetail{
				Reason: outsideReasons[edge.fact.Status], Line: edge.fact.Range.StartLine, Column: edge.fact.Range.StartColumn, NeedsApproval: true,
			}))
		}
	}
}

// mayLoadOutside reports an import of a file outside the tree that nothing about how it is written or where it stands
// keeps Claude Code from loading, once someone has approved it.
func (e importEdge) mayLoadOutside(maxHops int) bool {
	return isExternalStatus(e.fact.Status) && !e.isAlias && !e.mayBeAlias && e.cause == causeNone && e.fact.Hop <= maxHops &&
		isLoadedByName(e.name) && path.Base(e.name) != ".."
}

func isExternalStatus(status EdgeStatus) bool {
	switch status {
	case EdgeHome, EdgeAbsolute, EdgePathTraversal, EdgeSymlinkOutside:
		return true
	}
	return false
}

// outsideEdge returns the edge of token, whose path leads outside the repository unless it is several paths in one.
func (w *walker) outsideEdge(token importToken, edge importEdge) (_ importEdge, isEdge, ok bool) {
	if token.hidden {
		return importEdge{}, false, true
	}
	if joined, found, ok := w.joinedEdge(token, edge); found || !ok {
		return joined, found, ok
	}
	return edge, token.looksLikePath, true
}
