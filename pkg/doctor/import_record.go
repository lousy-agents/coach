package doctor

// recordImport records token's edge, if it is one, and queues for the next hop a real file it names that the checks
// have not reached. It reports false for more once max_edges stops the checks, and false for ok when the run must
// stop.
func (w *walker) recordImport(reach importReach, token importToken) (more, ok bool) {
	if !w.tick() {
		return false, false
	}
	edge, isEdge, ok := w.importEdgeOf(reach, token)
	if !ok || !isEdge {
		return true, ok
	}
	if len(w.imports.edges) == w.limits.MaxEdges {
		w.cutImports(reach.path)
		return false, true
	}
	w.imports.edges = append(w.imports.edges, edge)
	if target := edge.fact.To; edge.fact.Status == EdgeOK && !w.imports.reached[target] {
		w.imports.reached[target] = true
		w.imports.next = append(w.imports.next, importReach{path: target, real: target, hop: reach.hop + 1})
	}
	return true, true
}
