package doctor

// quietness is what a folderView settles to: quiet when no view reachable from it, itself included, through
// subfolders and links, skipped names aside and ignoring max_depth and the folders a copy is inside, holds an entry
// that decides by itself, so a copy of it never holds an agent file or reports a check undecided; loud when one does
// (consensus panel Q18).
type quietness int8

const (
	unsettled quietness = iota
	quiet
	loud
)

// quietSearch settles views as quiet or loud, depth first over the views a copy could enter, in Tarjan's form, so
// each view is worked out once per run, whatever the paths into it (review rounds 3 and 6, R3-H1, R2-M10, R6-H1).
type quietSearch struct {
	w     *walker
	cut   string
	index map[folderView]int
	low   map[folderView]int
	stack []folderView
	open  map[folderView]bool
}

// isQuiet reports whether view is quiet, and false as its second result when the walk must stop. A search that runs
// out of max_entries counts as loud, never as quiet (consensus panel Q18, rule 4).
func (w *walker) isQuiet(view folderView, cut string) (bool, bool) {
	if state := w.copies.quietness[view]; state != unsettled {
		return state == quiet, true
	}
	search := quietSearch{w: w, cut: cut, index: map[folderView]int{}, low: map[folderView]int{}, open: map[folderView]bool{}}
	isLoud, ok := search.visit(view)
	return !isLoud && ok, ok
}

// visit returns whether view reaches a loud view.
func (q *quietSearch) visit(view folderView) (bool, bool) {
	q.index[view], q.low[view] = len(q.index), len(q.index)
	q.stack, q.open[view] = append(q.stack, view), true
	isLoud, ok := q.search(view)
	if isLoud {
		q.settleLoud()
	}
	if ok && !isLoud && q.low[view] == q.index[view] {
		q.settleQuiet(view)
	}
	return isLoud, ok
}

func (q *quietSearch) search(view folderView) (bool, bool) {
	summary, ok := q.w.viewSummary(view, q.cut)
	if !ok || summary.decides {
		return ok, ok
	}
	for _, child := range summary.children {
		if isLoud, ok := q.edge(view, child.folderView); isLoud || !ok {
			return isLoud, ok
		}
	}
	return false, true
}

func (q *quietSearch) edge(view, child folderView) (bool, bool) {
	if !q.w.step() {
		return false, false
	}
	switch q.w.copies.quietness[child] {
	case quiet:
		return false, true
	case loud:
		return true, true
	}
	if q.open[child] {
		q.low[view] = min(q.low[view], q.index[child])
		return false, true
	}
	isLoud, ok := q.visit(child)
	q.low[view] = min(q.low[view], q.low[child])
	return isLoud, ok
}
