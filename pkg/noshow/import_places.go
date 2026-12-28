package noshow

import (
	"cmp"
	"slices"
)

// placeImports gives each edge its hop by the way Claude Code takes, marks those too deep to load, and leaves out those
// in a file no way meets, which Claude Code never reads.
func (w *walker) placeImports() {
	order := w.orderImports()
	placed, doubt := w.imports.edges[:0], w.newLoadDoubt(order)
	for _, edge := range w.imports.edges {
		edge = w.withoutLoaded(edge, order)
		switch hops := order.hops[w.imports.reached[edge.fromReal]]; {
		case hops < 0:
			w.noticeFailure(edge)
		case edge.aside != "" && w.isLoaded(edge.aside, order):
		case !edge.hidden || hops < order.maxHops && w.isLoaded(edge.fact.To, order):
			placed = append(placed, w.placed(edge, order, hops).withDoubt(doubt))
		}
	}
	placed = w.cutAsides(placed)
	slices.SortStableFunc(placed, func(a, b importEdge) int { return cmp.Compare(a.fact.Hop, b.fact.Hop) })
	w.imports.edges = placed
	w.placeLoaders()
	for _, edge := range placed {
		w.noticeFailure(edge)
	}
	w.imports.order = order
	for _, root := range w.imports.roots {
		if order.hops[w.imports.reached[root.real]] < 0 {
			delete(w.imports.loadedAt, root.real)
		}
	}
}

// placed returns edge with its hop, in a file that Claude Code reads hops from where it starts, and with the status that
// this gives it.
func (w *walker) placed(edge importEdge, order importOrder, hops int) importEdge {
	edge.fact.Hop = hops + 1
	edge.isPastHops = hops >= order.maxHops
	isLoaded := w.isLoaded(edge.fact.To, order)
	switch {
	case hops == order.maxHops && edge.wouldLoadNearer():
		edge.loadedElsewhere = isLoaded || edge.anyway.is
		edge.tooDeep, edge.fact.Status = edge.fact.Status, EdgeTooDeep
	case edge.fact.Status == EdgeOK && !isLoaded:
		edge.fact.Status, edge.sureness = EdgeAlreadyRead, sureImport
	}
	return edge
}

// isLoaded reports whether Claude Code loads the file real, by whatever import or by itself.
func (w *walker) isLoaded(real string, order importOrder) bool {
	to, reached := w.imports.reached[real]
	return reached && order.hops[to] >= 0
}

// noticeFailure says that the run could not look at what edge names, unless Claude Code does not come that far.
func (w *walker) noticeFailure(edge importEdge) {
	if edge.failure.Code != "" && edge.tooDeep == "" {
		w.noticeImportTarget(edge.failure.Path, edge.failure)
	}
}

// wouldLoadNearer reports an import that Claude Code would load fewer hops down, once its file is there and its path is
// written right. A finding that an import is too deep blocks, so one for which noshow cannot know that has none.
func (e importEdge) wouldLoadNearer() bool {
	return e.aside == "" && e.sureness != maybeImport && !neverLoads(e.fact.Status)
}
