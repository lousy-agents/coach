package doctor

import (
	"maps"
	"slices"
)

// noticeRuleOrder says for which folders the order of the rules, which the run does not know, may decide which imports are
// too deep. The findings go by the order that loads the most, so the run is incomplete when another would block on an
// import, or load a file less.
func (w *walker) noticeRuleOrder() {
	order := &w.imports.order
	if order.isCut || w.err != nil {
		return
	}
	for _, folder := range slices.Sorted(maps.Keys(order.late)) {
		open := order.openIn(folder)
		if w.err != nil || len(open) == 0 {
			continue
		}
		w.noticeUnverified(assumeRuleOrder, joinRepoPath(folder, ".claude/rules"), w.dependsOn(open), "")
	}
}

// dependsOn reports whether an import in one of the files in open loads a file that nothing loads in every order.
func (w *walker) dependsOn(open []int) bool {
	order := &w.imports.order
	isOpen := newTrail(len(order.hops))
	for _, file := range open {
		isOpen.mark(file)
	}
	return slices.ContainsFunc(w.imports.edges, func(edge importEdge) bool {
		if !w.tick() {
			return true
		}
		to, reached := w.imports.reached[edge.fact.To]
		return isOpen.has[w.imports.reached[edge.fromReal]] && edge.wouldLoadNearer() && (!reached || order.sure[to] < 0)
	})
}
