package policyproposal

import "slices"

// shortestChainsFrom holds, for every unit start reaches, the shortest import chain to it, and the first of equal
// chains when compared unit by unit. A breadth-first walk that visits neighbors in order finds that one first.
func (g unitGraph) shortestChainsFrom(start string) map[string][]string {
	chains := map[string][]string{}
	queue := [][]string{{start}}
	for len(queue) > 0 {
		for _, longer := range g.oneStepBeyond(queue[0]) {
			end := longer[len(longer)-1]
			if end != start && chains[end] == nil {
				chains[end] = longer
				queue = append(queue, longer)
			}
		}
		queue = queue[1:]
	}
	return chains
}

// oneStepBeyond is chain followed by each unit its end imports, in order.
func (g unitGraph) oneStepBeyond(chain []string) [][]string {
	var longer [][]string
	for _, next := range g.importedBy(chain[len(chain)-1]) {
		longer = append(longer, append(slices.Clone(chain), next))
	}
	return longer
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
