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

// findings runs the built-in rules over what the walk and the checks found, and returns their findings and the custom
// rules', which keepRuleFindings has already identified, with stable identities, in the documented order (AC-2.6,
// AC-7.1).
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
	found = append(found, w.rules.findings...)
	slices.SortStableFunc(found, compareFindings)
	return found
}

func (w *walker) criterionFindings(c criterion) []Finding {
	switch args := c.args; {
	case args.edgePresent != nil, args.externalImport != nil:
		return w.edgeFindings(c)
	case args.fileExists != nil && w.scope == nil:
		return w.presenceFindings(c, *args.fileExists)
	case args.danglingLink != nil:
		return w.danglingLinkFindings(c)
	case args.brokenReference != nil:
		return w.references.found
	case args.brokenMention != nil:
		return w.mentions.findings(c, w.limits)
	case args.frontmatterKey != nil:
		return w.keyProblems.findings(c, *args.frontmatterKey, w.limits)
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

// edgeStatuses returns which edges a rule about imports finds, by their status, or nil for any other rule. Every edge the
// import checks record starts in a file Claude Code loads, so a rule for another harness finds none (AC-2.1).
func (c criterion) edgeStatuses() func(EdgeStatus) bool {
	switch args := c.args; {
	case args.edgePresent != nil && args.edgePresent.FromHarness == "claude":
		return func(status EdgeStatus) bool {
			return slices.Contains(args.edgePresent.MalformedReasons, string(status))
		}
	case args.externalImport != nil && args.externalImport.FromHarness == "claude":
		return isExternalStatus
	}
	return nil
}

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
	return e.fact.Status == EdgeGlued || e.tooDeep == "" && slices.Contains(causesOfOneCheckout, e.cause)
}

// edgeFindings gives one finding for each edge the rule finds. A file Claude Code loads at several paths gets one finding
// at the first, listing the others.
func (w *walker) edgeFindings(c criterion) []Finding {
	matches := c.edgeStatuses()
	if matches == nil {
		return nil
	}
	found := []Finding{}
	for _, edge := range w.imports.edges {
		if edge.isFoundBy(matches) {
			found = append(found, w.edgeFinding(c, edge))
		}
	}
	return found
}

func (w *walker) edgeFinding(c criterion, edge importEdge) Finding {
	text := edgeText(edge)
	finding := newFinding(c, edge.fact.From)
	at := edge.fact.Range
	finding.Range = &at
	finding.Subject, finding.Evidence = edge.fact.Target, edge.evidence
	finding.Problem, finding.Remediation = text.problem, text.remediation
	switch {
	case edge.onlyWarns():
		finding.Severity, finding.Blocking = SeverityMedium, false
		if edge.fact.Status == EdgeGlued {
			finding.Confidence, finding.Basis = ConfidenceMedium, BasisHeuristic
		}
	case edge.isAlias, edge.tooDeep == "" && edge.sureness == likelyImport:
		finding.Confidence, finding.Basis = ConfidenceMedium, BasisHeuristic
	case edge.isSoft():
		finding.Severity, finding.Blocking, finding.Confidence, finding.Basis = SeverityLow, false, ConfidenceLow, BasisHeuristic
	}
	paths, leftOut := w.loadPathsOf(edge.fromReal, edge.fact.From, w.limits.MaxRelatedLocations)
	for _, path := range paths {
		related := at
		finding.RelatedLocations = append(finding.RelatedLocations, Location{Path: path, Range: &related})
	}
	finding.RelatedLocationsLeftOut = leftOut
	return finding
}

func newFinding(c criterion, path string) Finding {
	return Finding{
		RuleID: c.ID, RuleVersion: c.RuleVersion, Severity: c.Severity, Blocking: *c.Blocking,
		Confidence: ConfidenceHigh, Basis: BasisDeterministic, Path: path,
	}
}
