package noshow

// readingsOf returns the imports of holder as they are when it is loaded by itself, with each of several paths that touch one
// another, since only one of them may be left when something loads the others.
func (w *walker) readingsOf(holder importHolder) (edges []importEdge, ok bool) {
	for _, edge := range holder.edges {
		if edge.fact.Status != EdgeOK {
			edges = append(append(edges, edge), edge.parts...)
			continue
		}
		if edge.hidden {
			continue
		}
		if _, ok := w.importText(edge.fact.To); !ok {
			return nil, false
		}
		edge.fact.Status = w.textStatus(edge.fact.To)
		edges = append(edges, edge)
	}
	return edges, true
}

// wouldBeFoundLate reports an import that a rule finds only where Claude Code meets the file that holds it too late: at the
// last level, or once it takes what the import names for read.
func (e importEdge) wouldBeFoundLate(matches func(EdgeStatus) bool) bool {
	return e.wouldLoadNearer() && (matches(EdgeTooDeep) || e.fact.Status == EdgeOK && matches(EdgeAlreadyRead))
}
