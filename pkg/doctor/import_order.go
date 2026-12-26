package doctor

// importOrder finds how far each file of an importState stands from the files Claude Code loads by itself, by the way it
// takes: from each in turn, depth first, in the order the imports stand in, reading each file once, where it first meets
// it, so one it first meets at the last hop brings no import of its own although a shorter way follows (Claude Code
// 2.1.358; consensus panel round 23, Q4). importSessions gives the order it takes the files in, and where it starts again.
type importOrder struct {
	// targets are the files each file imports, in order, and imports marks one that holds an import, whatever it names.
	targets [][]int
	imports []bool
	// hops is the fewest hops at which any session meets each file, or -1 for none.
	hops []int
	// met holds the files the session has read, and doubtful those that it may have read, or at another hop,
	// since the order of some files it loads is not known.
	met, doubtful trail
	maxHops       int
	tick          func() bool
}

func (w *walker) newImportOrder() importOrder {
	count := len(w.imports.files)
	order := importOrder{targets: make([][]int, count), imports: make([]bool, count), hops: make([]int, count),
		met: newTrail(count), doubtful: newTrail(count), maxHops: w.spec.Limits.MaxImportHops, tick: w.tick}
	for i := range order.hops {
		order.hops[i] = -1
	}
	for _, edge := range w.imports.edges {
		from := w.imports.reached[edge.fromReal]
		order.imports[from] = true
		if to, reached := w.imports.reached[edge.fact.To]; reached && edge.fact.Status == EdgeOK {
			order.targets[from] = append(order.targets[from], to)
		}
	}
	return order
}

// meet notes that a session reads file, or may, hop hops from where it started.
func (o *importOrder) meet(file, hop int) {
	if o.hops[file] < 0 || hop < o.hops[file] {
		o.hops[file] = hop
	}
}

// read goes the session's way on through file, hop hops from where it started. It returns false when the run must stop.
func (o *importOrder) read(file, hop int) bool {
	o.met.mark(file)
	o.meet(file, hop)
	if hop == o.maxHops {
		return true
	}
	for _, target := range o.targets[file] {
		if !o.tick() || !o.met.has[target] && !o.read(target, hop+1) {
			return false
		}
	}
	return true
}
