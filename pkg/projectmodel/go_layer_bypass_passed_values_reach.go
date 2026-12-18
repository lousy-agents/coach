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
	walk := breadthFirstWalk{adjacency: adjacency, seen: map[string]bool{start: true}, queue: []string{start}}
	for node, ok := walk.next(); ok; node, ok = walk.next() {
		if goals[node] {
			return true
		}
		walk.enqueueNeighbours(node)
	}
	return false
}

type breadthFirstWalk struct {
	adjacency map[string][]string
	seen      map[string]bool
	queue     []string
}

func (w *breadthFirstWalk) next() (string, bool) {
	if len(w.queue) == 0 {
		return "", false
	}
	node := w.queue[0]
	w.queue = w.queue[1:]
	return node, true
}

func (w *breadthFirstWalk) enqueueNeighbours(node string) {
	for _, neighbour := range w.adjacency[node] {
		if !w.seen[neighbour] {
			w.seen[neighbour] = true
			w.queue = append(w.queue, neighbour)
		}
	}
}
