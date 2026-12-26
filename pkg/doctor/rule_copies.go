package doctor

import (
	"math"
	"slices"
	"strings"
)

// maxRuleTextBytes bounds a custom finding's problem and remediation, the rule's own words (consensus panel round 15,
// Q5).
const maxRuleTextBytes = 4096

// ownedFinding is the report's own copy of a custom rule's finding, so a change the rule makes later reaches no
// report: its rule_id set to the rule's, its id and fingerprint left for identify, its repository text cut and cleaned
// as a built-in finding's is (DR-15, AC-2.7), its problem and remediation cleaned and cut to maxRuleTextBytes (DR-10),
// and its related locations cut to maxRelated, the rest added to related_locations_left_out.
func ownedFinding(id string, finding Finding, maxRelated int) Finding {
	finding.RuleID, finding.ID, finding.Fingerprint = id, "", ""
	finding.Range = ownedRange(finding.Range)
	finding.Subject = ownedRepositoryText(finding.Subject)
	finding.Evidence = ownedRepositoryText(finding.Evidence)
	finding.Problem = ownedRuleText(finding.Problem)
	finding.Remediation = ownedRuleText(finding.Remediation)
	if finding.RelatedLocations != nil {
		kept := finding.RelatedLocations[:min(len(finding.RelatedLocations), maxRelated)]
		finding.RelatedLocationsLeftOut = saturatingAdd(finding.RelatedLocationsLeftOut, len(finding.RelatedLocations)-len(kept))
		locations := make([]Location, len(kept))
		for i, location := range kept {
			locations[i] = Location{Path: location.Path, Range: ownedRange(location.Range)}
		}
		finding.RelatedLocations = locations
	}
	return finding
}

// saturatingAdd adds two counts that are not negative, stopping at the largest int rather than wrapping to a negative
// count (review round 2, L1).
func saturatingAdd(a, b int) int {
	if a > math.MaxInt-b {
		return math.MaxInt
	}
	return a + b
}

// cutMark ends a rule's text that was cut, so a reader knows it does not end there (consensus panel round 16, Q5).
const cutMark = "…"

// ownedRuleText replaces a rule's invalid UTF-8 with U+FFFD, so the Go report reads as its JSON does, and then, when the
// result is longer than maxRuleTextBytes, cuts it at a character boundary and ends it with cutMark, the two within
// maxRuleTextBytes. It reads no more of the text than that needs; repair comes first, because it can make the text
// longer.
func ownedRuleText(text string) string {
	kept, cut := reportedRuleText(text)
	if !cut {
		return strings.Clone(kept)
	}
	return kept + cutMark
}

// reportedRuleText is the part of a rule's text the report keeps, without cutMark, and whether it was cut, so the
// contract can test what a reader will see (consensus panel round 17, Q3).
func reportedRuleText(text string) (kept string, cut bool) {
	repaired := repositoryText([]byte(text[:min(len(text), maxRuleTextBytes+1)]))
	if len(repaired) <= maxRuleTextBytes && len(text) <= maxRuleTextBytes {
		return repaired, false
	}
	kept, _ = cutText(repaired, maxRuleTextBytes-len(cutMark))
	return kept, true
}

func ownedRange(r *Range) *Range {
	if r == nil {
		return nil
	}
	owned := *r
	return &owned
}

// ownedRepositoryText cuts a rule's text as cutRepositoryText cuts the tree's, reading no more of it than that needs,
// and keeps truncated set when the rule had already cut it.
func ownedRepositoryText(text RepositoryText) RepositoryText {
	prefix := text.Text[:min(len(text.Text), maxRepositoryTextBytes+1)]
	cut := cutRepositoryText([]byte(prefix))
	cut.Truncated = cut.Truncated || text.Truncated
	return cut
}

// cloneFacts copies facts down to their strings, which Go never lets a rule change, so each rule gets facts of its own.
func cloneFacts(facts Facts) Facts {
	facts.AgentFiles = slices.Clone(facts.AgentFiles)
	facts.Files = slices.Clone(facts.Files)
	facts.Edges = slices.Clone(facts.Edges)
	facts.ApplyTo, facts.RulePaths = clonePatterns(facts.ApplyTo), clonePatterns(facts.RulePaths)
	return facts
}

func clonePatterns(facts []PathPatterns) []PathPatterns {
	cloned := make([]PathPatterns, len(facts))
	for i, fact := range facts {
		fact.Values = slices.Clone(fact.Values)
		cloned[i] = fact
	}
	return cloned
}
