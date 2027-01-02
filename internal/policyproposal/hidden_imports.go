package policyproposal

import "path"

// hiddenImports is what of the imports between packages was not followed.
type hiddenImports struct {
	packageOf map[string]string
	unseen    map[string]map[string]bool
	untraced  map[string]bool
}

func hiddenImportsOf(files []File, units unitGraph) hiddenImports {
	hidden := hiddenImports{packageOf: map[string]string{}, unseen: map[string]map[string]bool{}, untraced: map[string]bool{}}
	for _, file := range files {
		hidden.note(file, units)
	}
	return hidden
}

func (h hiddenImports) note(file File, units unitGraph) {
	unit, ok := units.unitHolding(path.Dir(file.Path))
	if !ok || LeftOutOfDerivation(path.Dir(file.Path)) {
		return
	}
	h.packageOf[unit] = file.Package
	h.untraced[unit] = h.untraced[unit] || len(file.Untraced) > 0
	for _, dir := range file.Unseen {
		h.addUnseen(unit, units.nodesNamedBy(dir))
	}
}

func (h hiddenImports) addUnseen(from string, to []string) {
	if h.unseen[from] == nil {
		h.unseen[from] = map[string]bool{}
	}
	for _, unit := range to {
		h.unseen[from][unit] = true
	}
}

// between is whether an import from one of two units of different packages to the other may have been missed.
func (h hiddenImports) between(a, b string) bool {
	return h.packageOf[a] != h.packageOf[b] && (h.unseen[a][b] || h.unseen[b][a] || h.untraced[a] || h.untraced[b])
}

// mayBreak is whether from may already import to, unseen.
func (h hiddenImports) mayBreak(from, to string) bool {
	return h.untraced[from] && h.packageOf[from] != h.packageOf[to]
}
