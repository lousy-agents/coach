package doctor

// recordImport records token's edge, if it is one, and queues a real file it names that the checks have not reached and
// that is within max_import_hops. It reports false for more once max_edges stops the checks, and false for ok when the
// run must stop.
func (w *walker) recordImport(reach importReach, token importToken) (more, ok bool) {
	if !w.tick() {
		return false, false
	}
	if token.isGlued && w.imports.gluedLeftOutAt != "" {
		return true, true
	}
	edge, isEdge, ok := w.importEdgeOf(reach, token)
	if !ok || !isEdge {
		return true, ok
	}
	if edge.fact.Status == EdgeGlued {
		w.recordGlued(edge)
		return true, true
	}
	if len(w.imports.edges)-len(w.imports.glued) == w.limits.MaxEdges {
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

// gluedPair is a file in which an @ after another character names the file to.
type gluedPair struct{ from, to string }

// recordGlued records edge, whose @ stands right after another character, unless the file has one of the same target. They
// are counted apart from the imports, so that they leave out none, whose finding may block. Which of them count is known
// only once every loaded file is, so it keeps up to gluedKept times max_edges until then, and none past that (third look at
// PR 1492, M11).
func (w *walker) recordGlued(edge importEdge) {
	pair := gluedPair{from: edge.fromReal, to: edge.fact.To}
	switch {
	case w.imports.glued[pair]:
	case len(w.imports.glued)/gluedKept >= w.limits.MaxEdges:
		w.imports.gluedLeftOutAt = edge.fact.From
	default:
		w.imports.glued[pair] = true
		w.imports.edges = append(w.imports.edges, edge)
	}
}

const gluedKept = 16

// cutGlued keeps the first max_edges of the edges of an @ right after another character, once those of a file that Claude
// Code loads are gone, and says so when it left some out. A second reading of claudeMdExcludes says nothing, since no
// such edge blocks.
func (w *walker) cutGlued(edges []importEdge) []importEdge {
	kept, glued, leftOutAt := edges[:0], 0, w.imports.gluedLeftOutAt
	for _, edge := range edges {
		if edge.fact.Status == EdgeGlued {
			glued++
		}
		switch {
		case edge.fact.Status != EdgeGlued || glued <= w.limits.MaxEdges:
			kept = append(kept, edge)
		case glued == w.limits.MaxEdges+1:
			leftOutAt = edge.fact.From
		}
	}
	if leftOutAt != "" && !w.rereading {
		w.noticeEdgeLimit(leftOutAt)
	}
	return kept
}
