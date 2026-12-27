package doctor

import "slices"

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
	// sure is hops by those ways alone that no order of the rules changes.
	sure []int
	// marking is set while a session goes through files it does not load.
	marking bool
	// doubt is the folder whose rules last left an order open, and late holds, for each such folder, the files with imports
	// that some order of its rules may first meet at the last hop. alone is what one file leads to by itself.
	doubt string
	late  map[string]map[int]bool
	alone trail
	// isCut marks an order that no session's way gave, since the run or its imports ended first.
	isCut bool
	// onFolder, when set, hears each folder below the root before a session goes through its files.
	onFolder func(folder string)
}

func (w *walker) newImportOrder() importOrder {
	count := len(w.imports.files)
	order := importOrder{targets: make([][]int, count), imports: make([]bool, count), hops: slices.Repeat([]int{-1}, count),
		met: newTrail(count), doubtful: newTrail(count), maxHops: w.spec.Limits.MaxImportHops, tick: w.tick,
		sure: slices.Repeat([]int{-1}, count), late: map[string]map[int]bool{}, alone: newTrail(count)}
	for _, edge := range w.imports.edges {
		from := w.imports.reached[edge.fromReal]
		order.imports[from] = order.imports[from] || edge.aside == ""
		if to, reached := w.imports.reached[edge.fact.To]; reached && edge.fact.Status == EdgeOK {
			order.targets[from] = append(order.targets[from], to)
		}
	}
	return order
}

// meet notes that a session reads file, or may, hop hops from where it started.
func (o *importOrder) meet(file, hop int) { o.hops[file] = nearer(o.hops[file], hop) }

// nearer returns the fewer of two counts of hops, where -1 is none.
func nearer(known, hop int) int {
	if known < 0 {
		return hop
	}
	return min(known, hop)
}

// read goes the session's way on through file, hop hops from where it started. It returns false when the run must stop.
func (o *importOrder) read(file, hop int) bool {
	o.met.mark(file)
	if !o.marking {
		o.meet(file, hop)
		o.sure[file] = nearer(o.sure[file], hop)
	}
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
