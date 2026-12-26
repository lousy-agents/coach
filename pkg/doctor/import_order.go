package doctor

// importOrder finds how far each file of an importState stands from the memory files by the way Claude Code takes: from
// each memory file depth first, in the order the imports stand in, reading each file once, where it first meets it, so
// one it first meets at the last hop brings no import of its own although a shorter way follows (Claude Code 2.1.358;
// consensus panel round 23, Q4). The order among memory files is not followed yet: each starts again (#1462).
type importOrder struct {
	// targets are the files each file imports, in order.
	targets [][]int
	// hops is the fewest hops at which any memory file's way meets each file, or -1 for none.
	hops []int
	// metFrom is the memory file whose way last met each file.
	metFrom []int
	maxHops int
	tick    func() bool
}

func (w *walker) newImportOrder() importOrder {
	files := w.imports.files
	order := importOrder{targets: make([][]int, len(files)), hops: make([]int, len(files)), metFrom: make([]int, len(files)),
		maxHops: w.spec.Limits.MaxImportHops, tick: w.tick}
	for i := range files {
		order.hops[i], order.metFrom[i] = -1, -1
	}
	for _, edge := range w.imports.edges {
		if to, reached := w.imports.reached[edge.fact.To]; reached && edge.fact.Status == EdgeOK {
			from := w.imports.reached[edge.fromReal]
			order.targets[from] = append(order.targets[from], to)
		}
	}
	return order
}

// read goes the way that starts at the memory file root through file, hop hops below it. It returns false when the run
// must stop.
func (o *importOrder) read(root, file, hop int) bool {
	o.metFrom[file] = root
	if o.hops[file] < 0 || hop < o.hops[file] {
		o.hops[file] = hop
	}
	if hop == o.maxHops {
		return true
	}
	for _, target := range o.targets[file] {
		if !o.tick() || o.metFrom[target] != root && !o.read(root, target, hop+1) {
			return false
		}
	}
	return true
}

// orderImports follows the way from each memory file. A run that ends first keeps the shortest way to each file, and so
// does one that max_edges stopped from recording every import, since one it left out may be on the way.
func (w *walker) orderImports() importOrder {
	order := w.newImportOrder()
	for i, file := range w.imports.files {
		if !w.imports.cut && (file.hop > 0 || order.read(i, i, 0)) {
			continue
		}
		for i, file := range w.imports.files {
			order.hops[i] = file.hop
		}
		return order
	}
	return order
}
