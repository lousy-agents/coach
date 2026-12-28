package noshow

import "slices"

// keepScopedEdges leaves the edges of the named files whose place among what Claude Code loads the run knows, and notes
// what it cannot tell of the others. An import too deep, or taken for read already, is one that another file the run did not
// read may load after all, so it decides nothing here.
func (w *walker) keepScopedEdges() {
	if w.scope == nil || w.err != nil {
		return
	}
	decided, met := map[string]bool{}, map[string][]importEdge{}
	for _, edge := range w.imports.edges {
		met[edge.fromReal] = append(met[edge.fromReal], edge)
	}
	for _, holder := range w.scope.holders {
		if w.isLoadDecided(holder, met[holder.real]) {
			decided[holder.real] = true
			continue
		}
		w.leaveLoadOpen(holder, met[holder.real])
	}
	w.imports.edges = slices.DeleteFunc(w.imports.edges, func(edge importEdge) bool { return !decided[edge.fromReal] })
}

// isLoadDecided reports a holder whose place among what Claude Code loads the run knows. met are its imports as the run met
// them.
func (w *walker) isLoadDecided(holder importHolder, met []importEdge) bool {
	at, isReached := w.imports.reached[holder.real]
	order := w.imports.order
	if !isReached || order.hops[at] < 0 {
		return !slices.ContainsFunc(holder.paths, func(path string) bool { return !w.imports.excludedPaths[path] }) && w.isExcluded(holder.real)
	}
	if w.imports.cut || order.hops[at] == order.maxHops {
		return order.hops[at] == 0
	}
	return !slices.ContainsFunc(met, func(edge importEdge) bool {
		return !edge.loadedElsewhere && (edge.tooDeep != "" || edge.fact.Status == EdgeAlreadyRead)
	})
}
