package doctor

import "strings"

// markAliases finds the imports that start with @/ and are likely a path alias of a web project, not an absolute path:
// those whose path after the @/ is there in the repository, from the root or, with a folder in it, from any folder, such
// as src (consensus panel round 23, Q6). It goes through the tree's files once, however many such imports there are.
func (w *walker) markAliases() {
	wanted := map[string][]int{}
	longest := 0
	for i, edge := range w.imports.edges {
		rest, isAlias := aliasPath(edge)
		if !isAlias {
			continue
		}
		target, ok := w.resolveImportTarget(".", rest)
		switch {
		case !ok:
			return
		case target.status == EdgeOK:
			w.imports.edges[i].isAlias = true
		case strings.Contains(rest, "/"):
			wanted[rest] = append(wanted[rest], i)
			longest = max(longest, len(rest))
		}
	}
	if len(wanted) == 0 {
		return
	}
	for _, file := range w.files {
		if !w.markAliasesOf(file.path, wanted, longest) {
			return
		}
	}
}

// markAliasesOf marks the imports in wanted, by their path after the @/, that the end of a file's path is one of. It
// returns false when the run must stop.
func (w *walker) markAliasesOf(path string, wanted map[string][]int, longest int) bool {
	meter := workMeter{tick: w.tick}
	for at := len(path) - 1; at >= 0 && len(path)-at-1 <= longest; at-- {
		if path[at] != '/' {
			continue
		}
		if !meter.charge(len(path) - at) {
			return false
		}
		for _, edge := range wanted[path[at+1:]] {
			w.imports.edges[edge].isAlias = true
		}
	}
	return w.tick()
}

// aliasPath returns the path after an import's @/, without punctuation that follows it.
func aliasPath(edge importEdge) (string, bool) {
	if edge.fact.Status != EdgeAbsolute {
		return "", false
	}
	return strings.CutPrefix(edge.name, "/")
}
