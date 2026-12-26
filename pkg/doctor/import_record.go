package doctor

// recordImport records token's edge, if it is one, and queues a real file it names that the checks have not reached and
// that is within max_import_hops. It reports false for more once max_edges stops the checks, and false for ok when the
// run must stop.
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
	w.imports.follow(edge, reach.way, w.spec.Limits.MaxImportHops)
	return true, true
}

// follow queues the file that edge leads to, from a file that way imports lead to.
func (s *importState) follow(edge importEdge, way, maxHops int) {
	if edge.fact.Status == EdgeOK && way < maxHops {
		s.reach(edge.fact.To, edge.fact.To, way+1)
	}
}
