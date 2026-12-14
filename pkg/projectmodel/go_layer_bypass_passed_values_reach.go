package projectmodel

// reachesSink is whether any of targets reaches a sink without passing through the required layer. A source is not a
// target of its own call: it is searched as a source, so what it reaches is reported there.
func (p *passedValueBounds) reachesSink(targets []string) bool {
	for _, target := range targets {
		if p.exempt[target] {
			continue
		}
		if p.reach(target) {
			return true
		}
	}
	return false
}

func (p *passedValueBounds) reach(target string) bool {
	if known, ok := p.reaches[target]; ok {
		return known
	}
	found := reachesAny(target, p.adjacency, p.sinks)
	p.reaches[target] = found
	return found
}

// reachesAny is whether a breadth-first walk of adjacency from start meets a node in goals.
func reachesAny(start string, adjacency map[string][]string, goals map[string]bool) bool {
	seen := map[string]bool{start: true}
	queue := []string{start}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if goals[node] {
			return true
		}
		queue = append(queue, unseenNeighbours(adjacency[node], seen)...)
	}
	return false
}

// unseenNeighbours returns the nodes not yet in seen, marking them seen.
func unseenNeighbours(nodes []string, seen map[string]bool) []string {
	var fresh []string
	for _, next := range nodes {
		if !seen[next] {
			seen[next] = true
			fresh = append(fresh, next)
		}
	}
	return fresh
}
