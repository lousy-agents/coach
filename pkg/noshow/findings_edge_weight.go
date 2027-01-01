package noshow

import "slices"

// isFoundBy reports an edge that a rule finds which looks for the statuses in matches.
func (e importEdge) isFoundBy(matches func(EdgeStatus) bool) bool {
	return matches(e.fact.Status) && !e.loadedElsewhere
}

// isSoft reports an edge that may well be no import at all, whose finding never blocks.
func (e importEdge) isSoft() bool {
	return e.tooDeep == "" && e.sureness == maybeImport
}

// causesOfOneCheckout are why a file is missing, or may be, in this checkout and there in another of the same commit.
var causesOfOneCheckout = []importCause{causeIgnored, causeIgnoredAndMarks, causeUndecided, causeUndecidedAndMarks, causeInSubmodule, causeInSubmoduleAndMarks}

// onlyWarns reports an edge that is likely a mistake, and whose finding still does not block: the @ may only name its file,
// or the file may be there in the clone it was written in (the maintainer, 2026-12-27, and consensus panel round 32, Q1),
// or Claude Code may load what it names by a way that the run did not see, or not come to the file that holds it.
func (e importEdge) onlyWarns() bool {
	return e.mayBeUnread || e.warnsWhereverItIs()
}

// warnsWhereverItIs reports an edge that only warns for what it names, whatever file holds it.
func (e importEdge) warnsWhereverItIs() bool {
	return e.aside != "" || e.mayLoad || e.anyway.is || e.tooDeep == "" && slices.Contains(causesOfOneCheckout, e.cause)
}
