package doctor

import "slices"

// hidesWays reports a notice of what the walk did not see, and which may hold a file that Claude Code loads by itself, whose
// imports the run then does not know. A link out of the repository holds none that lead back into it.
func hidesWays(notice Notice) bool {
	switch notice.Code {
	case NoticeLimitReached:
		return notice.Detail.Limit != "max_file_bytes"
	case NoticeUnreadableDirectory:
		return true
	case NoticeUnreadableFile:
		_, isAgents := agentsFolder(notice.Path)
		return isAgents || isClaudeMemoryFile(notice.Path)
	}
	return false
}

// mayMissWays reports whether Claude Code may load a file by a way that the run does not know: from a file that it did not
// see, or did not read, or by an import that max_edges left out. So a file that no known way loads may still load.
func (w *walker) mayMissWays(order importOrder) bool {
	return w.imports.cut || w.imports.hidesWays || slices.ContainsFunc(w.imports.files, func(file importReach) bool {
		hops, text := order.hops[w.imports.reached[file.real]], w.texts[file.real]
		return hops >= 0 && hops < order.maxHops && (text.err != nil || text.tooLarge)
	})
}

// withDoubt returns e as it is, or, when the run may have missed a way, without what only the ways it knows say: that Claude
// Code does not come to it, that nothing loads what its text names in vain, or that Claude Code loads the file that holds it.
func (e importEdge) withDoubt(doubt loadDoubt) importEdge {
	e.mayBeUnread = doubt.surelyLoaded != nil && !doubt.surelyLoaded[e.fromReal]
	if doubt.mayMissWays {
		e.isPastHops, e.mayLoad = false, e.tooDeep != "" || e.fact.Status == EdgeAlreadyRead || e.changesOnceLoaded()
	}
	return e
}
