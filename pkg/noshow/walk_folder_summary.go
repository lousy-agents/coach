package noshow

// viewSummary returns view's folderSummary, working it out only the first time, or false when the walk must stop.
func (w *walker) viewSummary(view folderView, cut string) (folderSummary, bool) {
	if summary, found := w.copies.summaries[view]; found {
		return summary, true
	}
	summary, ok := w.summarize(view, cut)
	if ok {
		w.copies.summaries[view] = summary
	}
	return summary, ok
}

// summarize works out the folderSummary of view, reporting false when the walk must stop. A malformed listing is
// summarized by the entries it kept, which a copy goes on to copy (review round 6, R6-M2).
func (w *walker) summarize(view folderView, cut string) (folderSummary, bool) {
	d, ok := w.lookDir(view.real)
	if !ok || !w.countListing(view.real, cut) {
		return folderSummary{}, false
	}
	if d.err != nil {
		return folderSummary{decides: true}, true
	}
	entries, ok := w.orderedEntries(view.real, d)
	if !ok {
		return folderSummary{}, false
	}
	own, ok := w.searchIgnoreFile(view.real, d)
	if !ok {
		return folderSummary{}, false
	}
	w.work += len(entries)
	summary := folderSummary{decides: d.malformed && !d.walked}
	for _, e := range entries {
		pruned, agent := w.searchPrunes(own, view, e, cut)
		if w.stopped {
			return folderSummary{}, false
		}
		if pruned {
			summary.decides = summary.decides || agent
			continue
		}
		summary = w.withEntry(summary, view, d.walked, e)
	}
	return summary, true
}

func (w *walker) withEntry(summary folderSummary, view folderView, walked bool, e orderedEntry) folderSummary {
	summary.decides = summary.decides || w.decidesCopy(view, walked, e)
	child, entered := w.copiedChild(view, e)
	if !entered {
		return summary
	}
	summary.children = append(summary.children, childView{folderView: child, link: e.kind == entryDirLink})
	return summary
}
