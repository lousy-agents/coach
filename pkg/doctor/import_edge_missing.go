package doctor

import "slices"

// missingEdge returns the edge of token, whose path from dir no file has; resolved is where that path leads. The path may
// be a file's without the text after it, or from the root.
func (w *walker) missingEdge(dir string, token importToken, edge importEdge, resolved importTarget) (_ importEdge, isEdge, ok bool) {
	if token.hidden {
		return importEdge{}, false, true
	}
	if edge.cause != causeMarks {
		if other, found, ok := w.otherEdge(dir, token, edge); found || !ok {
			return other, found, ok
		}
	}
	if bare, ok := token.withoutGluedText(); ok {
		target, ok := w.resolveImportTarget(dir, cleanedImport(bare.name()))
		if !ok {
			return importEdge{}, false, false
		}
		if target.status == EdgeMissingTarget {
			token, resolved, edge.cause = bare, target, causeMissingAndMarks
		}
	}
	switch token.meaning {
	case meansNothing:
		// The file is there when only marks stop the import, so the name may well be meant as its path (round 34, Q1).
		edge.sureness = maybeImport
		return edge, edge.cause == causeMarks, true
	case meansNoText:
		edge.fact.Status, edge.cause = EdgeNotText, causeMissingAndNoText
		return edge, true, true
	}
	meant, ok := w.isMeantAsFile(dir, token)
	switch {
	case !ok:
		return importEdge{}, false, false
	case !meant:
		edge.sureness = maybeImport
	default:
		edge.cause = w.causeOfAbsence(resolved, edge.cause)
	}
	return edge, true, w.err == nil
}

// causeOfAbsence returns why nothing is where target leads, when git says so: an ignore rule matches the path, or a link on
// the way to it, so that a clone may not have it though the one the import was written in does (the maintainer, 2026-12-27), or it lies in a
// submodule that is not checked out. Otherwise it returns cause.
func (w *walker) causeOfAbsence(target importTarget, cause importCause) importCause {
	hasMarks := cause == causeMissingAndMarks
	switch {
	case target.missing != "" && w.ignoresFile(target.missing), slices.ContainsFunc(target.links, w.ignoresFile):
		return either(hasMarks, causeIgnoredAndMarks, causeIgnored)
	case target.missing != "" && w.inAbsentSubmodule(target.missing):
		return either(hasMarks, causeInSubmoduleAndMarks, causeInSubmodule)
	}
	return cause
}

func either[T any](first bool, a, b T) T {
	if first {
		return a
	}
	return b
}
