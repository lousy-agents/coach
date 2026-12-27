package doctor

// asideNamed is a file, from, whose text names the file to where Claude Code reads no import, with the status that says why.
type asideNamed struct {
	from, to string
	status   EdgeStatus
}

// recordAside records edge, which has an aside, unless the file has one of the same target and status. They
// are counted apart from the imports, so that they leave out none, whose finding may block. Which of them count is known
// only once every loaded file is, so it keeps up to asidesKept times max_edges until then, and none past that (third look at
// PR 1492, M11).
func (w *walker) recordAside(edge importEdge) {
	named := asideNamed{from: edge.fromReal, to: edge.aside, status: edge.fact.Status}
	switch {
	case w.imports.asides[named]:
	case len(w.imports.asides)/asidesKept >= w.limits.MaxEdges:
		w.imports.asideLeftOutAt = edge.fact.From
	default:
		w.imports.asides[named] = true
		w.imports.edges = append(w.imports.edges, edge)
	}
}

const asidesKept = 16

// cutAsides keeps the first max_edges of the edges that have an aside, once those of a file that Claude
// Code loads are gone, and says so when it left some out. A second reading of claudeMdExcludes says nothing, since no
// such edge blocks.
func (w *walker) cutAsides(edges []importEdge) []importEdge {
	kept, asides, leftOutAt := edges[:0], 0, w.imports.asideLeftOutAt
	for _, edge := range edges {
		if edge.aside != "" {
			asides++
		}
		switch {
		case edge.aside == "" || asides <= w.limits.MaxEdges:
			kept = append(kept, edge)
		case asides == w.limits.MaxEdges+1:
			leftOutAt = edge.fact.From
		}
	}
	if leftOutAt != "" && !w.rereading {
		w.noticeEdgeLimit(leftOutAt)
	}
	return kept
}
