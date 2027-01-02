package policyproposal

import (
	"path"
	"slices"
)

// codeGraph is the imports of all the repository's code, directories in no unit included. It only withholds rules: a
// unit that already depends on another by any path makes "must not import" wrong. A node is a unit, or a directory
// that no unit speaks for.
type codeGraph struct {
	imports map[string][]string
}

func buildCodeGraph(files []File, units unitGraph) codeGraph {
	graph := codeGraph{imports: map[string][]string{}}
	for _, file := range files {
		from := units.nodeOf(path.Dir(file.Path))
		for _, imported := range slices.Concat(file.Imports, file.Unseen) {
			graph.imports[from] = append(graph.imports[from], units.nodesNamedBy(imported)...)
		}
	}
	return graph
}

// nodeOf keeps a left-out directory apart from the unit around it, so its own imports count only where it is imported.
func (g unitGraph) nodeOf(dir string) string {
	if unit, ok := g.unitHolding(dir); ok && !LeftOutOfDerivation(dir) {
		return unit
	}
	return dir
}

// nodesNamedBy is what an import of dir reaches: importing a left-out directory also counts as importing its unit.
func (g unitGraph) nodesNamedBy(dir string) []string {
	node := g.nodeOf(dir)
	if unit, ok := g.unitHolding(dir); ok && unit != node {
		return []string{node, unit}
	}
	return []string{node}
}

func (g codeGraph) reachedFrom(start string) map[string]bool {
	walk := reachWalk{reached: map[string]bool{}, queue: []string{start}}
	for i := 0; i < len(walk.queue); i++ {
		walk.visit(g.imports[walk.queue[i]])
	}
	return walk.reached
}

type reachWalk struct {
	reached map[string]bool
	queue   []string
}

func (w *reachWalk) visit(nodes []string) {
	for _, next := range nodes {
		if !w.reached[next] {
			w.reached[next] = true
			w.queue = append(w.queue, next)
		}
	}
}
