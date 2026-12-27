package doctor

import "slices"

// isFoundBy reports an edge that a rule finds which looks for the statuses in matches.
func (e importEdge) isFoundBy(matches func(EdgeStatus) bool) bool {
	return matches(e.fact.Status) && !e.loadedElsewhere
}

// isSoft reports an edge that may well be no import at all, whose finding never blocks.
func (e importEdge) isSoft() bool {
	return e.tooDeep == "" && e.sureness == maybeImport
}

// causesOfOneCheckout are why a file may be missing in this checkout and be there in another of the same commit.
var causesOfOneCheckout = []importCause{causeIgnored, causeIgnoredAndMarks, causeInSubmodule, causeInSubmoduleAndMarks}

// onlyWarns reports an edge that is likely a mistake, and whose finding still does not block: the @ may only name its file,
// or the file may be there in the clone it was written in (the maintainer, 2026-12-27, and consensus panel round 32, Q1).
func (e importEdge) onlyWarns() bool {
	return e.aside != "" || e.anyway.is || e.tooDeep == "" && slices.Contains(causesOfOneCheckout, e.cause)
}
