package doctor

import (
	"path"
	"strings"
)

// elsewhereEdge returns edge with why token loads nothing, when a file that Claude Code would load is there after all.
func (w *walker) elsewhereEdge(dir string, token importToken, edge importEdge) (_ importEdge, found, ok bool) {
	cause, start, ok := w.causeElsewhere(dir, token)
	if !ok || cause == causeNone {
		return importEdge{}, false, ok
	}
	edge.cause = cause
	if cause == causeTextAfter && meaningOfMissing([]byte(start)) != meansFile && !strings.Contains(start, "/") {
		edge.sureness = maybeImport
	}
	return edge, true, true
}

// causeElsewhere returns why token loads nothing when a file that Claude Code would load is there after all: from dir by
// one of the token's shorter paths, start, or else from the root, where no ./ or ../ says which folder is meant.
func (w *walker) causeElsewhere(dir string, token importToken) (cause importCause, start string, ok bool) {
	for _, from := range token.starts {
		if isFile, ok := w.wouldLoad(dir, from.name); isFile || !ok {
			return causeTextAfter, from.name, ok
		}
	}
	if dir == "." || token.tooLong || !mayBeFromRoot(token.target) {
		return causeNone, "", true
	}
	return w.causeFromRootOf(token)
}

func (w *walker) causeFromRootOf(token importToken) (cause importCause, start string, ok bool) {
	isFile, ok := w.wouldLoad(".", token.name())
	switch {
	case !ok:
		return causeNone, "", false
	case isFile && token.unmarked == "":
		return causeFromRoot, "", true
	case isFile:
		return causeFromRootAndMarks, "", true
	}
	for _, from := range token.starts {
		if isFile, ok := w.wouldLoad(".", from.name); isFile || !ok {
			return causeFromRootAndMarks, from.name, ok
		}
	}
	return causeNone, "", true
}

// mayBeFromRoot reports a relative path that does not say from which folder it is written.
func mayBeFromRoot(target string) bool {
	return !hasDotPrefix([]byte(target)) && !strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "~/")
}

// wouldLoad reports whether Claude Code would load the file that name names from dir. ok is false when the run must stop.
func (w *walker) wouldLoad(dir, name string) (isFile, ok bool) {
	target, ok := w.loadableFile(dir, name)
	return target.real != "", ok
}

// loadableFile returns the file that name names from dir when Claude Code would load it there, and no target otherwise.
func (w *walker) loadableFile(dir, name string) (importTarget, bool) {
	if !w.tick() {
		return importTarget{}, false
	}
	name = cleanedImport(name)
	target, ok := w.resolveImportTarget(dir, name)
	if !ok || target.status != EdgeOK || !isLoadedByName(name) || w.isExcluded(path.Join(dir, name)) {
		return importTarget{}, ok
	}
	return target, true
}
