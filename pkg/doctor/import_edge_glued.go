package doctor

// gluedEdge returns the edge of token, whose @ stands right after a character that keeps Claude Code from reading an
// import there. It is one only where the text names a file, from the folder of the file reach names or from the root.
func (w *walker) gluedEdge(reach importReach, token importToken) (edge importEdge, isEdge, ok bool) {
	dir := folderOf(reach.real)
	target, start, ok := w.firstLoadable(dir, token.starts)
	cause := causeNone
	if ok && target.real == "" && dir != "." && mayBeFromRoot(token.target) {
		target, start, ok = w.firstLoadable(".", token.starts)
		cause = causeFromRoot
	}
	if !ok || target.real == "" {
		return importEdge{}, false, ok
	}
	length := start.length + len("@")
	return importEdge{
		fact: Edge{
			From:   reach.path,
			Range:  token.rangeOf(length),
			Type:   edgeTypeHardImport,
			Target: cutRepositoryText([]byte(start.name)),
			To:     target.real,
			Status: EdgeGlued,
		},
		fromReal: reach.real,
		evidence: cutRepositoryText(token.written[:min(length, len(token.written))]),
		cause:    cause,
		name:     cleanedImport(start.name),
	}, true, true
}

func (w *walker) firstLoadable(dir string, starts []pathStart) (importTarget, pathStart, bool) {
	for _, start := range starts {
		if target, ok := w.loadableFile(dir, start.name); target.real != "" || !ok {
			return target, start, ok
		}
	}
	return importTarget{}, pathStart{}, true
}
