package policyproposal

import (
	"path"
	"slices"
)

// unitGraph is the import statements between units.
type unitGraph struct {
	units      []string
	statements map[string]map[string]int
}

// buildUnitGraph takes units from the directories of the files kept for derivation. An import is kept whatever
// directory it names inside a unit, so that production code importing a mocks package still depends on the unit
// around it, and no proposed rule is one the kept files already break.
func buildUnitGraph(files []File) unitGraph {
	kept := slices.DeleteFunc(slices.Clone(files), func(f File) bool { return leftOutOfDerivation(path.Dir(f.Path)) })
	dirs := make([]string, len(kept))
	for i, file := range kept {
		dirs[i] = path.Dir(file.Path)
	}
	graph := unitGraph{units: unitsOf(dirs), statements: map[string]map[string]int{}}
	for _, file := range kept {
		graph.addImportsOf(file)
	}
	return graph
}

func (g unitGraph) addImportsOf(file File) {
	from, ok := g.unitHolding(path.Dir(file.Path))
	if !ok {
		return
	}
	for _, imported := range file.Imports {
		if to, ok := g.unitHolding(imported); ok && to != from {
			g.addStatement(from, to)
		}
	}
}

func (g unitGraph) addStatement(from, to string) {
	if g.statements[from] == nil {
		g.statements[from] = map[string]int{}
	}
	g.statements[from][to]++
}
