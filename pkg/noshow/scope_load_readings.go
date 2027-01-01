package noshow

import "slices"

// leaveLoadOpen notes the rules that may find something in holder: where the file is loaded by itself, and where the run saw
// that it is met too late to load what it imports. A file that it could not read whole may hold any import.
func (w *walker) leaveLoadOpen(holder importHolder, met []importEdge) {
	edges, ok := w.readingsOf(holder)
	if !ok {
		return
	}
	edges = append(edges, met...)
	for _, c := range w.spec.Criteria {
		matches := c.edgeStatuses()
		if matches == nil || !holder.partly && !slices.ContainsFunc(edges, func(edge importEdge) bool { return edge.isFoundBy(matches) || edge.wouldBeFoundLate(matches) }) {
			continue
		}
		for _, path := range w.askedPaths(holder) {
			w.leaveOpen(openPlace{path: path, reason: ReasonLoadStatus}, c.ID, Range{})
		}
	}
}
