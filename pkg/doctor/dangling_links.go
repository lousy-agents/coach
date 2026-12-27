package doctor

import "slices"

// danglingLink is a link that leads to nothing, by the real path it is read at, with the paths where a rule reports it. Its
// text is not kept, since the caller's FS hands it out (docs/doctor/spec.md, "Host data").
type danglingLink struct {
	real  string
	paths []danglingPath
	// hasUnknown marks one that is also at a path where an agent may load it and no rule says so.
	hasUnknown bool
	leftOut    leftOutPaths
}

// danglingPath is one path at which an agent would load what a link that leads to nothing was to lead to: the place that the
// rule knows it by, and why nothing is there, when git says so.
type danglingPath struct {
	path  string
	place linkPlace
	cause danglingCause
}

// onlyWarns reports a path where the link's finding does not block.
func (p danglingPath) onlyWarns() bool { return p.place.Warns || p.cause != causeOfLink }

// settleDanglingLinks looks at each link that leads to nothing by all its paths, once claudeMdExcludes is known. Where a rule
// reports it, that decides what is there, so its notices no longer make the run incomplete (the maintainer, 2026-12-27, and
// consensus panel round 29, Q3; #1392), and neither do they where Claude Code would not load it.
func (w *walker) settleDanglingLinks() {
	w.leaveOutSkipped()
	decided := []string{}
	for _, real := range w.dead.met {
		link, ok := w.danglingLinkAt(real)
		if !ok {
			return
		}
		if w.scope.coversLink(link) {
			w.danglingLinks = append(w.danglingLinks, link)
		}
		if w.isDecided(link) {
			decided = append(append(decided, w.dead.at[real]...), w.dead.noticedAt[real])
		}
	}
	w.excuseDangling(decided)
}

// isDecided reports whether the run can tell what link costs: it blocks at one of its paths, or the run knows each of them.
func (w *walker) isDecided(link danglingLink) bool {
	return w.blocksAt(link) >= 0 || !link.hasUnknown && link.leftOut.all == 0
}

// blocksAt returns which of link's paths is the first where it blocks, and -1 when none is.
func (w *walker) blocksAt(link danglingLink) int {
	return slices.IndexFunc(link.paths, func(at danglingPath) bool { return !at.onlyWarns() && !w.isExcludedDangling(at.path) })
}

// isExcludedDangling reports a path of a memory file or rule, or of what may be a folder of rules, that claudeMdExcludes
// names.
func (w *walker) isExcludedDangling(path string) bool {
	return (isClaudeMemoryFile(path) || holdsClaudeRules(folderOf(path))) && w.isExcluded(path)
}

// danglingLinkAt returns the link at real with its paths, in path order, and false when the run must stop.
func (w *walker) danglingLinkAt(real string) (danglingLink, bool) {
	target, ok := w.resolveImportTarget(".", "./"+real)
	if !ok {
		return danglingLink{}, false
	}
	link := danglingLink{real: real, leftOut: w.dead.leftOut[real]}
	causes := map[bool]danglingCause{}
	for _, path := range slices.Compact(slices.Sorted(slices.Values(w.dead.at[real]))) {
		if !w.tick() {
			return danglingLink{}, false
		}
		place, isPlace := w.spec.linkPlaceAt(path)
		if !isPlace {
			link.hasUnknown = true
			continue
		}
		cause, found := causes[place.isFile()]
		if !found {
			cause = w.causeOfDangling(real, target, place)
			causes[place.isFile()] = cause
		}
		link.paths = append(link.paths, danglingPath{path: path, place: place, cause: cause})
		if w.isExcludedDangling(path) {
			w.noticeExcluded(path)
		}
	}
	return link, w.err == nil
}

// isAtOrAbove reports whether the link is at one of paths or at a folder above one, so that its finding says why no file is
// there.
func (l danglingLink) isAtOrAbove(paths []string) bool {
	return slices.ContainsFunc(l.paths, func(at danglingPath) bool {
		return slices.ContainsFunc(paths, func(path string) bool { return path == at.path || isBelow(path, at.path) })
	})
}

// isOneOf reports whether the link is at a path that args looks for.
func (l danglingLink) isOneOf(args fileExistsArgs) bool {
	return slices.ContainsFunc(l.paths, func(at danglingPath) bool { return presenceMatches(args, at.path) })
}
