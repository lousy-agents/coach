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
		from, ok := graph.unitHolding(path.Dir(file.Path))
		if !ok {
			continue
		}
		for _, imported := range file.Imports {
			if to, ok := graph.unitHolding(imported); ok && to != from {
				graph.addStatement(from, to)
			}
		}
	}
	return graph
}

func (g unitGraph) addStatement(from, to string) {
	if g.statements[from] == nil {
		g.statements[from] = map[string]int{}
	}
	g.statements[from][to]++
}

// shortestChainsFrom holds, for every unit start reaches, the shortest import chain to it, and the first of equal
// chains when compared unit by unit. A breadth-first walk that visits neighbors in order finds that one first.
func (g unitGraph) shortestChainsFrom(start string) map[string][]string {
	chains := map[string][]string{}
	queue := [][]string{{start}}
	for len(queue) > 0 {
		chain := queue[0]
		queue = queue[1:]
		for _, next := range g.importedBy(chain[len(chain)-1]) {
			if next == start || chains[next] != nil {
				continue
			}
			chains[next] = append(slices.Clone(chain), next)
			queue = append(queue, chains[next])
		}
	}
	return chains
}

func (g unitGraph) importedBy(unit string) []string {
	imported := make([]string, 0, len(g.statements[unit]))
	for to := range g.statements[unit] {
		imported = append(imported, to)
	}
	slices.Sort(imported)
	return imported
}

func (g unitGraph) restsOnOneStatement(chain []string) bool {
	for i := 0; i+1 < len(chain); i++ {
		if g.statements[chain[i]][chain[i+1]] == 1 {
			return true
		}
	}
	return false
}
