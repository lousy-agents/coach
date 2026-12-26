package doctor

import "strings"

// markAliases finds the imports that start with @/ and are likely a path alias of a web project, not an absolute path.
func (w *walker) markAliases() {
	names := []string{}
	for _, edge := range w.imports.edges {
		if name, isAlias := aliasPath(edge); isAlias {
			names = append(names, name)
		}
	}
	aliases := w.aliasesAmong(names)
	for i, edge := range w.imports.edges {
		if name, isAlias := aliasPath(edge); isAlias {
			w.imports.edges[i].isAlias = aliases[name]
		}
	}
}

// aliasPath returns the path after an import's @/, without punctuation that follows it.
func aliasPath(edge importEdge) (string, bool) {
	if edge.fact.Status != EdgeAbsolute {
		return "", false
	}
	return strings.CutPrefix(edge.name, "/")
}
