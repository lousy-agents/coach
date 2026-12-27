package doctor

// asideEdge returns the edge of token, which Claude Code reads no import at for the reason token.aside. It is one only where
// the text names a file, from the folder of the file reach names or from the root.
func (w *walker) asideEdge(reach importReach, token importToken) (edge importEdge, isEdge, ok bool) {
	near, ok := w.nearestLoadable(folderOf(reach.real), token.starts)
	if !ok || near.real == "" {
		return importEdge{}, false, ok
	}
	length := near.start.length + len("@")
	return importEdge{
		fact: Edge{
			From:   reach.path,
			Range:  token.rangeOf(length),
			Type:   edgeTypeHardImport,
			Target: cutRepositoryText([]byte(near.start.name)),
			To:     near.real,
			Status: token.aside,
		},
		fromReal: reach.real,
		evidence: cutRepositoryText(token.written[:min(length, len(token.written))]),
		cause:    near.cause,
		name:     cleanedImport(near.start.name),
		aside:    near.real,
	}, true, true
}

// edgeBeforeColon returns edge, of a token that names nothing and has a line number or a name after its path, as one that is
// not meant as an import, when a file has the path before the colon.
func (w *walker) edgeBeforeColon(dir string, token importToken, edge importEdge) (_ importEdge, isFound, ok bool) {
	if token.beforeColon.name == "" {
		return importEdge{}, false, true
	}
	near, ok := w.nearestLoadable(dir, []pathStart{token.beforeColon})
	edge.cause, edge.aside = near.cause, near.real
	if len(extensionOf([]byte(token.beforeColon.name))) == 0 {
		edge.sureness = maybeImport
	}
	return edge, near.real != "", ok
}

// nearLoadable is a file that Claude Code would load by the path start, and causeFromRoot when it is one only from the root.
type nearLoadable struct {
	real  string
	start pathStart
	cause importCause
}

// nearestLoadable returns the file that the first of starts names that names one, from dir or else from the root.
func (w *walker) nearestLoadable(dir string, starts []pathStart) (nearLoadable, bool) {
	if near, ok := w.firstLoadable(dir, starts, causeNone); near.real != "" || !ok || dir == "." || !mayBeFromRoot(starts[0].name) {
		return near, ok
	}
	return w.firstLoadable(".", starts, causeFromRoot)
}

func (w *walker) firstLoadable(dir string, starts []pathStart, cause importCause) (nearLoadable, bool) {
	for _, start := range starts {
		if target, ok := w.loadableFile(dir, start.name); target.real != "" || !ok {
			return nearLoadable{real: target.real, start: start, cause: cause}, ok
		}
	}
	return nearLoadable{}, true
}
