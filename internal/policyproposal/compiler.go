package policyproposal

import (
	"path"
	"slices"
)

// packageGraph is which package directory imports which in every build configuration, so a conditional file adds its
// directory and nothing else. It holds every package given, left-out directories included, because the compiler builds
// them all.
type packageGraph struct {
	imports map[string][]string
	main    map[string]bool
	reached map[string]map[string]bool
}

func buildPackageGraph(files []File) packageGraph {
	graph := packageGraph{imports: map[string][]string{}, main: map[string]bool{}, reached: map[string]map[string]bool{}}
	for _, file := range files {
		graph.add(file)
	}
	return graph
}

func (g *packageGraph) add(file File) {
	dir := path.Dir(file.Path)
	if file.Conditional {
		g.imports[dir] = append(g.imports[dir], []string{}...)
		return
	}
	g.imports[dir] = append(g.imports[dir], file.Imports...)
	g.main[dir] = g.main[dir] || file.Main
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
	reached := g.reachedFrom(start)
	return !slices.ContainsFunc(targets, func(target string) bool { return !reached[target] })
}

func (g packageGraph) reachedFrom(start string) map[string]bool {
	if reached, known := g.reached[start]; known {
		return reached
	}
	walk := reachWalk{reached: map[string]bool{}, queue: []string{start}}
	for i := 0; i < len(walk.queue); i++ {
		walk.visit(g.imports[walk.queue[i]])
	}
	g.reached[start] = walk.reached
	return walk.reached
}
