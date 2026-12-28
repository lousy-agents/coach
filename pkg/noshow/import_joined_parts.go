package noshow

// joinedParts returns the edges of the paths in the text of whole, token's, and whether the first text there is one of them.
func (w *walker) joinedParts(token importToken, whole importEdge) (parts []importEdge, isFirst, ok bool) {
	texts := joinedTexts(token.written[1:])
	if len(texts) == 1 {
		return nil, false, true
	}
	for i, text := range texts {
		part, isEdge, ok := w.joinedPart(token.part(text), whole)
		if !ok {
			return nil, false, false
		}
		if isEdge {
			parts, isFirst = append(parts, part), isFirst || i == 0
		}
	}
	return parts, isFirst, true
}

// joinedPart returns the edge that token, one of the paths in the text of whole, would have by itself, but for what the path
// that touches it does.
func (w *walker) joinedPart(token importToken, whole importEdge) (edge importEdge, isEdge, ok bool) {
	edge, isEdge, ok = w.importEdgeOf(importReach{path: whole.fact.From, real: whole.fromReal}, token)
	if !ok || !isEdge {
		return importEdge{}, false, ok
	}
	switch {
	case edge.fact.Status == EdgeOK:
		edge.names, edge.cause = []string{edge.fact.To}, causeJoined
		edge.fact.To, edge.fact.Status, edge.sureness = "", EdgeMissingTarget, sureImport
		if mayBeNoPath(token.name()) {
			edge.sureness = maybeImport
		}
	case edge.fact.Status == EdgeExcluded:
		return importEdge{}, false, true
	case edge.fact.Status == EdgeMissingTarget:
		edge.cause = joinedCause(edge.cause)
	}
	return edge, true, true
}

// part returns the token of the path that written, which is t's text after its @, holds at text.
func (t importToken) part(text byteRange) importToken {
	part := importToken{line: t.line, column: t.column + text.start, length: text.end - text.start + 1, readIn: t.readIn, written: t.written[text.start : text.end+1]}
	part.readTarget(part.written[1:])
	return part
}
