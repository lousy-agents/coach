package doctor

import "slices"

// importHolder is a named file that holds an import, with its imports as they are when Claude Code loads the file by itself.
type importHolder struct {
	walkedFile
	// paths are all the paths that the run was given for the file, or, where it was given none, one that leads to it.
	paths []string
	edges []importEdge
	// partly marks a file that the run could not read, or not to its end, so that it may hold more imports.
	partly bool
}

// findImportsIn notes file as a holder when Claude Code would follow a token in it, were it to load the file. Which file
// has the settings that decide some of them is read first.
func (w *walker) findImportsIn(file walkedFile) {
	if !isLoadedByName(file.path) || w.isKnownHolder(file) {
		return
	}
	text, ok := w.importText(file.real)
	partly := text.err != nil || text.tooLarge || text.imports.leftOut
	if !ok || !partly && len(text.imports.tokens) == 0 {
		return
	}
	w.readScopeSettings()
	edges, ok := w.edgesByThemselves(file, text)
	if ok && (partly || len(edges) > 0) {
		w.scope.holderAt[file.real] = len(w.scope.holders)
		w.scope.holders = append(w.scope.holders, importHolder{walkedFile: file, paths: []string{file.path}, edges: edges, partly: partly})
	}
}

// isKnownHolder reports a file that another path led to before, and notes this path too.
func (w *walker) isKnownHolder(file walkedFile) bool {
	at, isKnown := w.scope.holderAt[file.real]
	if !isKnown {
		return false
	}
	holder := &w.scope.holders[at]
	if !slices.Contains(holder.paths, file.path) {
		holder.paths = append(holder.paths, file.path)
	}
	return true
}

func (w *walker) edgesByThemselves(file walkedFile, text agentText) (edges []importEdge, ok bool) {
	for _, token := range text.imports.tokens {
		if !w.tick() {
			return nil, false
		}
		edge, isEdge, ok := w.importEdgeOf(importReach{path: file.path, real: file.real}, token)
		if !ok {
			return nil, false
		}
		if isEdge {
			edges = append(edges, edge)
		}
	}
	return edges, true
}

// askedPaths returns the paths of holder that the caller gave.
func (w *walker) askedPaths(holder importHolder) []string {
	asked := slices.DeleteFunc(slices.Clone(holder.paths), func(path string) bool { return !w.scope.asked[path] })
	if len(asked) == 0 {
		return holder.paths
	}
	return asked
}
