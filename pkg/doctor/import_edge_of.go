package doctor

// importEdgeOf resolves token, found in the file reach names, into an edge. It reports false for isEdge when the
// token is not an import after all: one that is not clearly a path and names nothing a harness would load, as Claude
// Code leaves such prose alone.
func (w *walker) importEdgeOf(reach importReach, token importToken) (importEdge, bool, bool) {
	target := unescapeSpaces(token.path)
	edge := importEdge{
		fact: Edge{
			From:   reach.path,
			Range:  Range{StartLine: token.line, EndLine: token.line, StartColumn: token.column, EndColumn: token.column + token.end - token.start},
			Type:   edgeTypeHardImport,
			Target: cutRepositoryText(target),
			Hop:    reach.hop + 1,
		},
		fromReal:      reach.real,
		evidence:      cutRepositoryText(append([]byte{'@'}, token.path...)),
		looksLikePath: token.looksLikePath,
	}
	switch {
	case reach.hop+1 > w.spec.Limits.MaxImportHops:
		edge.fact.Status = EdgeTooDeep
		return edge, token.looksLikePath, true
	case token.tooLong:
		edge.fact.Status = EdgeMissingTarget
		return edge, token.looksLikePath, true
	}
	resolved, ok := w.resolveImportTarget(folderOf(reach.real), string(target))
	if !ok {
		return importEdge{}, false, false
	}
	edge.fact.Status, edge.fact.To = resolved.status, resolved.real
	return edge, !isProse(token, resolved.status), true
}

// isProse reports a token that is not clearly a path whose target makes it prose rather than an import: it names
// nothing inside the tree, or, in the middle of a line, a directory, such as "see @docs".
func isProse(token importToken, status EdgeStatus) bool {
	if token.looksLikePath {
		return false
	}
	switch status {
	case EdgeMissingTarget, EdgeHome, EdgeAbsolute, EdgePathTraversal, EdgeSymlinkOutside:
		return true
	case EdgeNotRegular:
		return token.midLine
	}
	return false
}
