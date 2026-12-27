package doctor

import "slices"

// addGluedContext admits what may stand in for an AGENTS.md that holder names with an @ right after another character, since
// only one that Claude Code does not load by itself is left open there.
func (w *walker) addGluedContext(holder importHolder) {
	for _, edge := range holder.edges {
		if _, isAgents := agentsFolder(edge.fact.To); edge.fact.Status == EdgeGlued && isAgents {
			w.addLoadContext(edge.fact.To)
		}
	}
}

// gluedFix is for an author who may have meant only to name the file, so it does not ask for an import first (consensus panel
// rounds 29 and 35).
const gluedFix = "Claude Code loads nothing here because a character stands right before the `@`: put a space before it to import the file, or put the path in backticks if you only meant to name it."

// leaveGluedOpen takes out the edges of an @ right after another character and notes the rules that find them, since a file
// that the run did not read may load what that names, and then a full run says nothing (council round 35, Q1).
func (w *walker) leaveGluedOpen() {
	if w.scope == nil {
		return
	}
	w.imports.edges = slices.DeleteFunc(w.imports.edges, func(edge importEdge) bool {
		if edge.fact.Status != EdgeGlued {
			return false
		}
		fix := gluedFix
		if edge.cause == causeFromRoot {
			fix += gluedFromRootRemediation
		}
		w.leaveEdgeOpen(edge, openPlace{path: edge.fact.From, reason: ReasonLoadStatus, fix: fix}, edge.fact.Range)
		return true
	})
}
