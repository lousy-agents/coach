package doctor

// missingEdge returns the edge of token, whose path from dir no file has.
func (w *walker) missingEdge(dir string, token importToken, edge importEdge) (_ importEdge, isEdge, ok bool) {
	if token.hidden || token.meaning == meansNothing {
		return importEdge{}, false, true
	}
	if token.meaning == meansNoText {
		edge.fact.Status, edge.cause = EdgeNotText, causeMissingAndNoText
		return edge, true, true
	}
	meant, ok := w.isMeantAsFile(dir, token)
	if !meant {
		edge.sureness = maybeImport
	}
	return edge, true, ok
}
