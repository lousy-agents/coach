package policyproposal

import (
	"cmp"
	"slices"
)

// Derive proposes "A must not import B" for every pair of units where B reaches A through imports and A does not reach
// B. The result depends on the set of files and their imports, not on the order either is given in.
func Derive(files []File) Proposal {
	graph := buildUnitGraph(files)
	chains := make(map[string]map[string][]string, len(graph.units))
	for _, unit := range graph.units {
		chains[unit] = graph.shortestChainsFrom(unit)
	}

	var proposal Proposal
	names := layerNamesFor(graph.units)
	named := map[string]bool{}
	for i, a := range graph.units {
		for _, b := range graph.units[i+1:] {
			aReachesB, bReachesA := chains[a][b] != nil, chains[b][a] != nil
			switch {
			case aReachesB && bReachesA:
				proposal.Cycles.add(a, b)
			case !aReachesB && !bReachesA:
				proposal.Unrelated.add(a, b)
			default:
				from, to := a, b
				if aReachesB {
					from, to = b, a
				}
				chain := chains[to][from]
				proposal.Rules = append(proposal.Rules, Rule{From: names[from], To: names[to], Chain: chain, Weak: graph.restsOnOneStatement(chain)})
				named[from], named[to] = true, true
			}
		}
	}

	for unit := range named {
		proposal.Layers = append(proposal.Layers, Layer{Name: names[unit], Prefixes: []string{unit}})
	}
	slices.SortFunc(proposal.Layers, func(x, y Layer) int { return cmp.Compare(x.Name, y.Name) })
	slices.SortFunc(proposal.Rules, func(x, y Rule) int {
		return cmp.Or(cmp.Compare(x.From, y.From), cmp.Compare(x.To, y.To))
	})
	return proposal
}
