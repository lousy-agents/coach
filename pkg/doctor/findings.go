package doctor

import (
	"slices"
	"strings"
)

// maxRepositoryTextBytes bounds each string a finding copies from the tree (DR-15, AC-2.7).
const maxRepositoryTextBytes = 1024

// cutRepositoryText converts text for the report and cuts it to maxRepositoryTextBytes, reading no more than one byte
// past that, as copyRepositoryText does for applyTo values.
func cutRepositoryText(text []byte) RepositoryText {
	prefix := text[:min(len(text), maxRepositoryTextBytes+1)]
	cut, truncated := cutText(repositoryText(prefix), maxRepositoryTextBytes)
	return RepositoryText{Text: strings.Clone(cut), Truncated: truncated}
}

// findings runs the built-in rules over what the walk and the checks found, and returns their findings with stable
// identities, in the documented order (AC-2.6).
func (w *walker) findings() []Finding {
	inUse := w.harnessesInUse()
	found := []Finding{}
	for _, c := range w.spec.Criteria {
		if c.AppliesToHarness != appliesToAllHarnesses && !inUse[c.AppliesToHarness] {
			continue
		}
		found = append(found, w.criterionFindings(c)...)
	}
	identify(found)
	slices.SortStableFunc(found, compareFindings)
	return found
}

func (w *walker) criterionFindings(c criterion) []Finding {
	switch args := c.args; {
	case args.edgePresent != nil:
		return w.edgeFindings(c, args.edgePresent.FromHarness, func(status EdgeStatus) bool {
			return slices.Contains(args.edgePresent.MalformedReasons, string(status))
		})
	case args.externalImport != nil:
		return w.edgeFindings(c, args.externalImport.FromHarness, isExternalStatus)
	case args.fileExists != nil:
		return w.presenceFindings(c, *args.fileExists)
	}
	return nil
}

func isExternalStatus(status EdgeStatus) bool {
	switch status {
	case EdgeHome, EdgeAbsolute, EdgePathTraversal, EdgeSymlinkOutside:
		return true
	}
	return false
}

// edgeFindings gives one finding for each edge whose status matches, from the import roots: every edge the import
// checks record starts in one, so a rule for another harness finds none (AC-2.1). A file Claude Code loads at
// several paths gets one finding at the first, listing the others.
func (w *walker) edgeFindings(c criterion, fromHarness string, matches func(EdgeStatus) bool) []Finding {
	if fromHarness != "claude" {
		return nil
	}
	found := []Finding{}
	for _, edge := range w.imports.edges {
		if matches(edge.fact.Status) && !edge.loadedElsewhere {
			found = append(found, w.edgeFinding(c, edge))
		}
	}
	return found
}

func (w *walker) edgeFinding(c criterion, edge importEdge) Finding {
	text := edgeTexts[edge.fact.Status]
	finding := newFinding(c, edge.fact.From)
	at := edge.fact.Range
	finding.Range = &at
	finding.Subject, finding.Evidence = edge.fact.Target, edge.evidence
	finding.Problem, finding.Remediation = text.problem, text.remediation
	if !edge.looksLikePath {
		finding.Confidence, finding.Basis = ConfidenceMedium, BasisHeuristic
		finding.Remediation = proseRemediation + text.remediation
	}
	for _, path := range w.relatedPaths(edge) {
		related := at
		finding.RelatedLocations = append(finding.RelatedLocations, Location{Path: path, Range: &related})
	}
	return finding
}

// relatedPaths returns the other paths at which Claude Code loads the file that holds edge, in path order, at most
// max_related_locations of them, so a file linked from many paths cannot make the report grow with links times edges.
// A finding that lists fewer than there are gets one limit-reached notice at its path, and the run is incomplete, as
// for apply_to (review round 1, H1; consensus panel round 11, Q22).
func (w *walker) relatedPaths(edge importEdge) []string {
	paths := w.loadPathsOf(edge.fromReal, edge.fact.From)
	limit := w.spec.Limits.MaxRelatedLocations
	if len(paths) <= limit {
		return paths
	}
	notice := newNotice(NoticeLimitReached, edge.fact.From, NoticeDetail{Limit: "max_related_locations", Value: int64(limit)})
	if !slices.Contains(w.imports.notices, notice) {
		w.imports.notices = append(w.imports.notices, notice)
	}
	return paths[:limit]
}

func newFinding(c criterion, path string) Finding {
	return Finding{
		RuleID: c.ID, RuleVersion: c.RuleVersion, Severity: c.Severity, Blocking: *c.Blocking,
		Confidence: ConfidenceHigh, Basis: BasisDeterministic, Path: path,
	}
}
