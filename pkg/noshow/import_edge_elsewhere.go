package noshow

import (
	"path"
	"strings"
)

// fileElsewhere is a file that is there though a token loads nothing for it: real, and why it does not load. start is the
// token's shorter path that names it, or empty when all of the token does.
type fileElsewhere struct {
	cause importCause
	real  string
	start pathStart
}

// elsewhereEdge returns edge with why token loads nothing, when a file that Claude Code would load is there after all.
func (w *walker) elsewhereEdge(dir string, token importToken, edge importEdge) (_ importEdge, found, ok bool) {
	there, ok := w.findElsewhere(dir, token)
	if !ok || there.cause == causeNone {
		return importEdge{}, false, ok
	}
	edge.cause, edge.names = there.cause, []string{there.real}
	if there.start.name != "" && mayBeNoPath(there.start.name) {
		edge.sureness = maybeImport
	}
	return edge, true, true
}

// mayBeNoPath reports the path of a file that may be a name of another kind all the same: one with no extension, or one of
// code with no folder, unless it starts with ./ or ../ (council round 37).
func mayBeNoPath(path string) bool {
	return meaningOfMissing([]byte(path)) != meansFile && (len(extensionOf([]byte(path))) == 0 || !strings.Contains(path, "/"))
}

// findElsewhere returns the file that Claude Code would load after all: from dir by one of the token's shorter paths, or else
// from the root, where no ./ or ../ says which folder is meant.
func (w *walker) findElsewhere(dir string, token importToken) (_ fileElsewhere, ok bool) {
	if there, ok := w.firstOfStarts(dir, token.starts, causeTextAfter); there.cause != causeNone || !ok {
		return there, ok
	}
	if dir == "." || token.tooLong || !mayBeFromRoot(token.target) {
		return fileElsewhere{}, true
	}
	target, ok := w.loadableFile(".", token.name())
	switch {
	case !ok:
		return fileElsewhere{}, false
	case target.real != "":
		return fileElsewhere{cause: either(token.unmarked == "", causeFromRoot, causeFromRootAndMarks), real: target.real}, true
	}
	return w.firstOfStarts(".", token.starts, causeFromRootAndMarks)
}

func (w *walker) firstOfStarts(dir string, starts []pathStart, cause importCause) (fileElsewhere, bool) {
	near, ok := w.firstLoadable(dir, starts, cause)
	if !ok || near.real == "" {
		return fileElsewhere{}, ok
	}
	return fileElsewhere{cause: cause, real: near.real, start: near.start}, true
}

// mayBeFromRoot reports a relative path that does not say from which folder it is written.
func mayBeFromRoot(target string) bool {
	return !hasDotPrefix([]byte(target)) && !strings.HasPrefix(target, "/") && !strings.HasPrefix(target, "~/")
}

// loadableFile returns the file that name names from dir when Claude Code would load it there, and no target otherwise. ok is
// false when the run must stop.
func (w *walker) loadableFile(dir, name string) (_ importTarget, ok bool) {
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
