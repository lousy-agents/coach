package noshow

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
	// causeOfLinkUndecided is one where the run cannot tell whether git ignores the link or what it leads to.
	causeOfLinkUndecided
	// causeLeadsIntoSubmodule is one that leads into a submodule that is not checked out.
	causeLeadsIntoSubmodule
)

// causeOfDangling returns why the link at real, which leads where target says, leads to nothing (consensus panel round 32,
// Q1).
func (w *walker) causeOfDangling(real string, target importTarget, place linkPlace) danglingCause {
	link, led := w.ignoreAnswerFor(real), w.ignoresBehind(real, target, place)
	switch {
	case link == gitIgnores:
		return causeLinkIgnored
	case led == gitIgnores:
		return causeLeadsToIgnored
	case target.missing != "" && w.inAbsentSubmodule(target.missing):
		return causeLeadsIntoSubmodule
	case link == ignoreUnknown, led == ignoreUnknown:
		return causeOfLinkUndecided
	}
	return causeOfLink
}

// ignoresBehind returns whether git ignores a link past the one at real, or the missing path that they lead to: as a file,
// where the agent loads a file at place, and otherwise also as a folder.
func (w *walker) ignoresBehind(real string, target importTarget, place linkPlace) ignoreAnswer {
	past := target.links[slices.Index(target.links, real)+1:]
	if target.missing == "" {
		return w.ignoreAnswerFor(past...)
	}
	answer := w.ignoreAnswerFor(append(slices.Clone(past), target.missing)...)
	if answer == gitIgnores || place.isFile() {
		return answer
	}
	switch w.fateOf(missingPath{at: target.missing, plain: true}) {
	case missingIgnored:
		return gitIgnores
	case missingUndecided:
		return ignoreUnknown
	}
	return answer
}
