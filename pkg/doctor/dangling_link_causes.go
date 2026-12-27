package doctor

import "slices"

// danglingCause is why a link may lead to nothing in this checkout and to something in another of the same commit.
type danglingCause int

const (
	// causeOfLink is any other: the link leads to nothing in every checkout.
	causeOfLink danglingCause = iota
	// causeLinkIgnored is a link that git ignores itself.
	causeLinkIgnored
	// causeLeadsToIgnored is one that leads to a missing path that git ignores.
	causeLeadsToIgnored
	// causeLeadsIntoSubmodule is one that leads into a submodule that is not checked out.
	causeLeadsIntoSubmodule
)

// causeOfDangling returns why the link at real, which leads where target says, leads to nothing (consensus panel round 32,
// Q1).
func (w *walker) causeOfDangling(real string, target importTarget, place linkPlace) danglingCause {
	past := target.links[slices.Index(target.links, real)+1:]
	switch {
	case w.ignoresFile(real):
		return causeLinkIgnored
	case slices.ContainsFunc(past, w.ignoresFile), target.missing != "" && w.ignoresAt(target.missing, place):
		return causeLeadsToIgnored
	case target.missing != "" && w.inAbsentSubmodule(target.missing):
		return causeLeadsIntoSubmodule
	}
	return causeOfLink
}

// ignoresAt reports whether git ignores the missing path that a link at place leads to: as a file, where the agent loads a
// file there, and otherwise also as a folder.
func (w *walker) ignoresAt(missing string, place linkPlace) bool {
	return w.ignoresFile(missing) || !place.isFile() && w.fateOf(missingPath{at: missing, plain: true}) == missingIgnored
}
