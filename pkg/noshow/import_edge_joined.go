package noshow

import "slices"

// maxJoinedPaths is how many paths that touch one another noshow tells apart. It takes the text of more as one, and does not
// say of it that something else loads what it names.
const maxJoinedPaths = 4

// joinedEdge returns edge, of a token that holds several paths with no space between them, with an edge for each path that
// names a file or is surely meant to, when one of them at least is there and may be meant as an import. When only one does,
// and other text comes before it, that is the edge. When only the first does, what touches it is other text, and the edge is
// not found here (consensus panel round 34, Q3).
func (w *walker) joinedEdge(token importToken, edge importEdge) (_ importEdge, found, ok bool) {
	parts, isFirst, ok := w.joinedParts(token, edge)
	isThere := slices.ContainsFunc(parts, func(part importEdge) bool { return len(part.names) > 0 })
	switch {
	case !ok || !isThere || len(parts) == 1 && isFirst:
		return importEdge{}, false, ok
	case len(parts) == 1:
		return parts[0], true, true
	}
	edge.fact.Status, edge.fact.To = EdgeMissingTarget, ""
	edge = edge.withParts(parts)
	if len(parts) > maxJoinedPaths {
		edge.parts = nil
	}
	return edge, true, true
}

// withParts returns e as the edge of parts, which is as sure an import as the surest of them that would block by itself: no
// folder, picture or file outside the repository does.
func (e importEdge) withParts(parts []importEdge) importEdge {
	e.cause = joinedCause(either(slices.ContainsFunc(parts, importEdge.isFromRoot), causeFromRoot, causeTextAfter))
	e.parts, e.sureness = parts, maybeImport
	for _, part := range parts {
		if part.aside == "" && part.fact.Status == EdgeMissingTarget {
			e.sureness = min(e.sureness, part.sureness)
		}
	}
	return e
}

// joinedCause returns the cause that says what cause does and that another path touches the text.
func joinedCause(cause importCause) importCause {
	switch cause {
	case causeTextAfter, causeMarks:
		return causeJoined
	case causeFromRoot, causeFromRootAndMarks:
		return causeFromRootAndJoined
	case causeNone, causeMissingAndMarks:
		return causeMissingAndJoined
	}
	return cause
}

// otherEdge returns the edge of token when a file is there under another reading of its text: as one of several paths, before
// a colon in it, or from another folder than dir.
func (w *walker) otherEdge(dir string, token importToken, edge importEdge) (_ importEdge, isEdge, ok bool) {
	if joined, found, ok := w.joinedEdge(token, edge); found || !ok {
		return joined, found, ok
	}
	if before, found, ok := w.edgeBeforeColon(dir, token, edge); found || !ok {
		return before, found, ok
	}
	return w.elsewhereEdge(dir, token, edge)
}
