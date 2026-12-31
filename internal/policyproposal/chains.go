package policyproposal

import "slices"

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
