package doctor

import (
	"slices"
)

// danglingLinkFindings gives one finding for each link, at the first of its paths where it blocks, or else at the first,
// with the others listed.
func (w *walker) danglingLinkFindings(c criterion) []Finding {
	found := []Finding{}
	for _, link := range w.danglingLinks {
		paths, ok := w.reportedPaths(link)
		if !ok {
			break
		}
		if len(paths) == 0 {
			continue
		}
		first := max(0, slices.IndexFunc(paths, func(at danglingPath) bool { return !at.onlyWarns() }))
		finding := paths[first].finding(c)
		finding.RelatedLocationsLeftOut = link.leftOut.reported
		for _, other := range slices.Delete(paths, first, first+1) {
			finding.relate(Location{Path: other.path}, w.limits.MaxRelatedLocations)
		}
		found = append(found, finding)
	}
	return found
}

// reportedPaths returns the paths of link that claudeMdExcludes does not name, and false when the run must stop.
func (w *walker) reportedPaths(link danglingLink) ([]danglingPath, bool) {
	paths := []danglingPath{}
	for _, at := range link.paths {
		if !w.goesOn() {
			return nil, false
		}
		if !w.isExcludedDangling(at.path) {
			paths = append(paths, at)
		}
	}
	return paths, true
}

// goesOn counts one step of building the findings. A run that has already ended still gives those it knows of.
func (w *walker) goesOn() bool { return w.err != nil || w.tick() }

func (p danglingPath) finding(c criterion) Finding {
	finding := newFinding(c, p.path)
	finding.Subject = cutRepositoryText([]byte(p.path))
	text := danglingTexts[p.cause]
	finding.Problem, finding.Remediation = p.place.danglingProblem()+text.problem, p.place.withoutHook(text.remediation)+noEmptyFileRemediation
	if p.onlyWarns() {
		finding.Severity, finding.Blocking = SeverityMedium, false
	}
	if p.place.Warns {
		finding.Confidence, finding.Basis = ConfidenceMedium, BasisHeuristic
	}
	return finding
}

// blockingLinks returns the links whose finding blocks.
func (w *walker) blockingLinks() []blockedImport {
	blocking := []blockedImport{}
	for _, link := range w.danglingLinks {
		if w.tick() && w.blocksAt(link) >= 0 {
			blocking = append(blocking, blockedImport{rule: danglingLinkMethod, real: link.real})
		}
	}
	return blocking
}
