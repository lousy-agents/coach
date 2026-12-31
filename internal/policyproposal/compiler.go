package policyproposal

import (
	"path"
	"slices"
)

// packageGraph is which package directory imports which. It holds every package given, left-out directories included,
// because the compiler builds them all.
type packageGraph struct {
	imports map[string][]string
	main    map[string]bool
}

func buildPackageGraph(files []File) packageGraph {
	graph := packageGraph{imports: map[string][]string{}, main: map[string]bool{}}
	for _, file := range files {
		dir := path.Dir(file.Path)
		graph.imports[dir] = append(graph.imports[dir], file.Imports...)
		graph.main[dir] = graph.main[dir] || file.Main
	}
	return graph
}

// packagesUnder is the packages of a unit.
func (g packageGraph) packagesUnder(unit string) []string {
	var packages []string
	for dir := range g.imports {
		if within(dir, unit) {
			packages = append(packages, dir)
		}
	}
	return packages
}

// rejectedByCompiler is whether Go already rejects every import from a package of the unit from to one of the unit to:
// each such import would name a main package or close an import cycle.
func (g packageGraph) rejectedByCompiler(from, to string) bool {
	importers := g.packagesUnder(from)
	return !slices.ContainsFunc(g.packagesUnder(to), func(imported string) bool {
		return !g.main[imported] && !g.reachesAll(imported, importers)
	})
}

func (g packageGraph) reachesAll(start string, targets []string) bool {
	reached := map[string]bool{}
	queue := []string{start}
	for i := 0; i < len(queue); i++ {
		for _, next := range g.imports[queue[i]] {
			if !reached[next] {
				reached[next] = true
				queue = append(queue, next)
			}
		}
	}
	return !slices.ContainsFunc(targets, func(target string) bool { return !reached[target] })
}
