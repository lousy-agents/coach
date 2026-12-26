package doctor

import (
	"cmp"
	"slices"
)

// placeImports gives each edge its hop by the way Claude Code takes, marks those too deep to load, and leaves out those
// in a file no way meets, which Claude Code never reads.
func (w *walker) placeImports() {
	order := w.orderImports()
	placed := w.imports.edges[:0]
	for _, edge := range w.imports.edges {
		hops := order.hops[w.imports.reached[edge.fromReal]]
		if hops < 0 || edge.hidden && hops == order.maxHops {
			continue
		}
		edge.fact.Hop = hops + 1
		if hops == order.maxHops && edge.wouldLoadNearer() {
			to, reached := w.imports.reached[edge.fact.To]
			edge.loadedElsewhere = reached && order.hops[to] >= 0
			edge.tooDeep, edge.fact.Status = edge.fact.Status, EdgeTooDeep
		}
		placed = append(placed, edge)
	}
	slices.SortStableFunc(placed, func(a, b importEdge) int { return cmp.Compare(a.fact.Hop, b.fact.Hop) })
	w.imports.edges = placed
	for _, edge := range placed {
		if edge.failure.Code != "" && edge.tooDeep == "" {
			w.noticeImportTarget(edge.failure.Path, edge.failure)
		}
	}
}

// wouldLoadNearer reports an import that Claude Code would load fewer hops down, once its file is there and its path is
// written right. A finding that an import is too deep blocks, so one for which doctor cannot know that has none.
func (e importEdge) wouldLoadNearer() bool {
	return e.sureness != maybeImport && !neverLoads(e.fact.Status)
}
