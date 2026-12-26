package doctor

// orderImports follows each session's way. A run that ends first keeps the shortest way to each file, and so does one that
// max_edges stopped from recording every import, since one it left out may be on the way.
func (w *walker) orderImports() importOrder {
	order := w.newImportOrder()
	sessions := w.newImportSessions()
	if !w.imports.cut && order.follow(sessions.memory) && order.follow(sessions.agents) {
		return order
	}
	for i, file := range w.imports.files {
		order.hops[i] = file.hop
	}
	return order
}

// follow goes the way of places' root, then that of each folder below it. It returns false when the run must stop.
func (o *importOrder) follow(places loadPlaces) bool {
	if root, found := places["."]; found && !o.loadEach(root.atStart()) {
		return false
	}
	o.backTo(sessionMark{})
	open := []sessionMark{}
	for _, folder := range places.belowRoot() {
		for len(open) > 0 && !isBelow(folder, open[len(open)-1].folder) {
			o.backTo(open[len(open)-1])
			open = open[:len(open)-1]
		}
		open = append(open, sessionMark{folder: folder, met: len(o.met.marked), doubtful: len(o.doubtful.marked)})
		if !o.loadEach(places[folder].below()) {
			return false
		}
	}
	o.backTo(sessionMark{})
	return true
}

// sessionMark is what a session had read when it came to a folder.
type sessionMark struct {
	folder        string
	met, doubtful int
}

func (o *importOrder) backTo(mark sessionMark) {
	o.met.backTo(mark.met)
	o.doubtful.backTo(mark.doubtful)
}

func (o *importOrder) loadEach(groups [][]int) bool {
	for _, group := range groups {
		if len(group) > 0 && !o.load(group) {
			return false
		}
	}
	return true
}
