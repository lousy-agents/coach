package doctor

import (
	"path"
	"strings"
)

// importCause is what stops an import that names a path Claude Code finds nothing at, when the way it is written does.
type importCause int8

const (
	causeNone importCause = iota
	// causeMarks is punctuation after the path of a file that is there, and causeMissingAndMarks after one that is not.
	causeMarks
	causeMissingAndMarks
	// causeBackslash is a backslash in the path, where Claude Code ends it.
	causeBackslash
	// causeOutsideAndMarks is punctuation after the path of a file outside the repository, where doctor does not look.
	causeOutsideAndMarks
	// causeMissingAndNoText is an extension that would keep Claude Code from loading the file, which is not there either.
	causeMissingAndNoText
)

// importSureness is how sure doctor is that a token whose finding it gives is an import.
type importSureness int8

const (
	sureImport importSureness = iota
	// likelyImport names something in the repository, or outside it, and is not clearly a path.
	likelyImport
	// maybeImport names nothing and may be a package, a path alias or code.
	maybeImport
)

// importEdgeOf resolves token, found in the file reach names, into an edge, whatever hop it is at. It reports false for
// isEdge when the token is not an import after all: one that names nothing Claude Code would load, and that is hidden or
// reads as something else.
func (w *walker) importEdgeOf(reach importReach, token importToken) (edge importEdge, isEdge, ok bool) {
	dir := folderOf(reach.real)
	resolved, cause, ok := w.importTokenTarget(dir, token)
	if !ok {
		return importEdge{}, false, false
	}
	edge = importEdge{
		fact: Edge{
			From:   reach.path,
			Range:  Range{StartLine: token.line, EndLine: token.line, StartColumn: token.column, EndColumn: token.column + token.length},
			Type:   edgeTypeHardImport,
			Target: cutRepositoryText([]byte(token.target)),
			To:     resolved.real,
			Status: resolved.status,
		},
		fromReal: reach.real,
		evidence: cutRepositoryText(token.written),
		cause:    cause,
		hidden:   token.hidden,
		failure:  resolved.failure,
	}
	if token.uncut != "" && !token.hidden && loadsNothing(token.target, resolved.status) {
		edge.fact.Target, edge.fact.To, edge.fact.Status = cutRepositoryText([]byte(token.uncut)), "", EdgeMissingTarget
		edge.cause = causeBackslash
		return edge, true, true
	}
	switch resolved.status {
	case EdgeMissingTarget:
		return w.missingEdge(dir, token, edge)
	case EdgeNotText:
		isEdge = !token.hidden
	case EdgeNotRegular:
		isEdge = !token.hidden && (token.looksLikePath || token.namesFolder)
	case EdgeHome, EdgeAbsolute, EdgePathTraversal, EdgeSymlinkOutside:
		isEdge = !token.hidden && token.looksLikePath
	default:
		isEdge = true
	}
	if token.hidden || !token.looksLikePath && !token.namesFolder {
		edge.sureness = likelyImport
	}
	return edge, isEdge, true
}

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

// importTokenTarget resolves the path token names from dir, and says why Claude Code loads nothing for it when that is
// how it is written. A regular file whose name keeps Claude Code from loading it has status EdgeNotText.
func (w *walker) importTokenTarget(dir string, token importToken) (importTarget, importCause, bool) {
	if token.tooLong {
		return importTarget{status: EdgeMissingTarget}, causeNone, true
	}
	name := cleanedImport(token.name())
	resolved, ok := w.resolveImportTarget(dir, name)
	switch {
	case resolved.status == EdgeOK && !isLoadedByName(name):
		resolved.status = EdgeNotText
	case token.unmarked == "":
	case resolved.status == EdgeOK:
		return importTarget{status: EdgeMissingTarget}, causeMarks, ok
	case resolved.status == EdgeMissingTarget:
		return resolved, causeMissingAndMarks, ok
	case isExternalStatus(resolved.status):
		return resolved, causeOutsideAndMarks, ok
	}
	return resolved, causeNone, ok
}

// cleanedImport works out the . and .. segments of a relative target, and drops doubled slashes and one at its end, as
// text, which is how Claude Code finds the path to open: nope/../a.md is a.md whether or not there is a folder nope.
func cleanedImport(target string) string {
	if strings.HasPrefix(target, "~") || strings.HasPrefix(target, "/") || isDrivePath(target) {
		return target
	}
	return path.Clean(target)
}

// loadsNothing reports a target that Claude Code surely loads nothing for. It may load a file outside the tree, or one
// the run could not look at.
func loadsNothing(target string, status EdgeStatus) bool {
	switch status {
	case EdgeMissingTarget, EdgeNotRegular, EdgeNotText:
		return true
	case EdgePathTraversal:
		return path.Base(cleanedImport(target)) == ".."
	}
	return false
}

// neverLoads reports a target Claude Code would not load at any depth, or that lies outside the tree, where the run
// cannot know.
func neverLoads(status EdgeStatus) bool {
	return isExternalStatus(status) || status == EdgeNotRegular || status == EdgeNotText
}
