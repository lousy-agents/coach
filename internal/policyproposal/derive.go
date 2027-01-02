package policyproposal

import (
	"cmp"
	"slices"
)

// Derive proposes "A must not import B" for every pair of units where B reaches A through units and A does not reach B
// through any code. The result depends on the set of files and their imports, not on the order either is given in.
func Derive(files []File) Proposal {
	units := buildUnitGraph(files)
	d := newDerivation(units, buildCodeGraph(files, units), buildPackageGraph(files))
	d.hidden = hiddenImportsOf(files, units)
	for i, a := range d.graph.units {
		for _, b := range d.graph.units[i+1:] {
			d.judge(a, b)
		}
	}
	return d.sortedProposal()
}

type derivation struct {
	graph    unitGraph
	packages packageGraph
	chains   map[string]map[string][]string
	uses     map[string]map[string]bool
	names    map[string]string
	named    map[string]bool
	proposal Proposal
	hidden   hiddenImports
}

func newDerivation(graph unitGraph, code codeGraph, packages packageGraph) *derivation {
	d := &derivation{graph: graph, packages: packages, chains: map[string]map[string][]string{}, uses: map[string]map[string]bool{}, names: layerNamesFor(graph.units), named: map[string]bool{}}
	for _, unit := range graph.units {
		d.chains[unit] = graph.shortestChainsFrom(unit)
		d.uses[unit] = code.reachedFrom(unit)
	}
	return d
}

func (d *derivation) judge(a, b string) {
	aReachesB, bReachesA := d.chains[a][b] != nil, d.chains[b][a] != nil
	switch {
	case d.uses[a][b] && d.uses[b][a]:
		d.proposal.Cycles.add(a, b)
	case bReachesA:
		d.forbid(a, b)
	case aReachesB:
		d.forbid(b, a)
	case d.hidden.between(a, b):
		d.proposal.NotFollowed.add(a, b)
	default:
		d.proposal.Unrelated.add(a, b)
	}
}

// forbid proposes that from must not import to, which reaches it.
func (d *derivation) forbid(from, to string) {
	if d.hidden.mayBreak(from, to) {
		d.proposal.NotFollowed.add(min(from, to), max(from, to))
		return
	}
	chain := d.chains[to][from]
	d.proposal.Rules = append(d.proposal.Rules, Rule{From: d.names[from], To: d.names[to], Chain: chain, Weak: d.graph.restsOnOneStatement(chain), CompilerEnforced: d.packages.rejectedByCompiler(from, to)})
	d.named[from], d.named[to] = true, true
}

func (d *derivation) sortedProposal() Proposal {
	for unit := range d.named {
		d.proposal.Layers = append(d.proposal.Layers, Layer{Name: d.names[unit], Prefixes: []string{unit}})
	}
	slices.SortFunc(d.proposal.Layers, func(x, y Layer) int { return cmp.Compare(x.Name, y.Name) })
	slices.SortFunc(d.proposal.Rules, func(x, y Rule) int {
		return cmp.Or(cmp.Compare(x.From, y.From), cmp.Compare(x.To, y.To))
	})
	return d.proposal
}
