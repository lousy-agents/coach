package doctor

import "slices"

// finishImportEdges sets the status of each edge to a regular file from what reading the file found, and gives the
// notices a target nothing else reports needs: one too large to read, or one that could not be read, leaves its own
// imports unchecked, so the run is incomplete. An agent file's own check reports those at its paths. When the run
// ended before such a file was read, its edge is left out, since nothing decided it.
func (w *walker) finishImportEdges() {
	w.imports.edges = slices.DeleteFunc(w.imports.edges, func(edge importEdge) bool {
		_, read := w.texts[edge.fact.To]
		return edge.fact.Status == EdgeOK && !read
	})
	for i := range w.imports.edges {
		edge := &w.imports.edges[i].fact
		if edge.Status != EdgeOK {
			continue
		}
		text := w.texts[edge.To]
		switch {
		case text.err != nil:
			edge.Status = EdgeUnreadable
			w.noticeImportTarget(edge.To, newNotice(NoticeUnreadableFile, edge.To, reasonDetail(fileErrorReason(text.err))))
		case text.tooLarge:
			edge.Status = EdgeTooLarge
			w.noticeImportTarget(edge.To, newNotice(NoticeLimitReached, edge.To,
				NoticeDetail{Limit: "max_file_bytes", Value: w.limits.MaxFileBytes}))
		}
	}
}

// walkNoticed reports whether the walk gave notice. It looks among the notices at notice's path alone, since the walk can
// give one for each link, and a check one for each target (review round 3).
func (w *walker) walkNoticed(notice Notice) bool {
	return slices.ContainsFunc(w.noticesAt(notice.Path), notice.equal)
}

// noticesAt returns the notices the walk gave for path.
func (w *walker) noticesAt(path string) []Notice {
	if w.noticed == nil {
		w.noticed = map[string][]Notice{}
	}
	for ; w.noticedUntil < len(w.notices); w.noticedUntil++ {
		given := w.notices[w.noticedUntil]
		w.noticed[given.Path] = append(w.noticed[given.Path], given)
	}
	return w.noticed[path]
}

// noticeImportTarget gives notice at real once, unless the walk, or the agent check of an agent file there, gives it.
func (w *walker) noticeImportTarget(real string, notice Notice) {
	if w.imports.noticed[real] || w.agentReals[real] || w.walkNoticed(notice) {
		return
	}
	w.imports.noticed[real] = true
	w.imports.notices = append(w.imports.notices, notice)
}
