package doctor

import (
	"io/fs"
	"strings"
	"unicode/utf8"
)

var basisKnown = map[Basis]bool{BasisDeterministic: true, BasisHeuristic: true}

// maxFindingPathBytes bounds a custom finding's path and each related location's, which the report copies whole.
const maxFindingPathBytes = 4096

// contractBreaks lists the clauses of the custom-finding contract a rule's finding breaks (OQ-34), by the names of the
// report fields they cover, in byte order, so a check-failed notice can say which fields to fix (consensus panel round
// 15, Q2). An empty list means the report can carry the finding.
func contractBreaks(id string, finding Finding) []string {
	_, severity := severityRank[finding.Severity]
	_, confidence := confidenceRank[finding.Confidence]
	checks := []struct {
		field string
		met   bool
	}{
		{"basis", basisKnown[finding.Basis]},
		{"confidence", confidence},
		{"path", validFindingPath(finding.Path)},
		{"problem", hasText(finding.Problem)},
		{"range", validPlacedRange(finding.Path, finding.Range)},
		{"related_locations", validLocations(finding.RelatedLocations)},
		{"related_locations_left_out", finding.RelatedLocationsLeftOut >= 0},
		{"remediation", hasText(finding.Remediation)},
		{"rule_id", finding.RuleID == "" || finding.RuleID == id},
		{"rule_version", finding.RuleVersion >= 1},
		{"severity", severity},
	}
	var breaks []string
	for _, check := range checks {
		if !check.met {
			breaks = append(breaks, check.field)
		}
	}
	return breaks
}

// hasText reports whether the part of a rule's text the report keeps holds anything but white space, as unicode.IsSpace
// has it; a zero-width character counts as text, since the set of format characters grows with each Unicode version.
func hasText(text string) bool {
	kept, _ := reportedRuleText(text)
	return strings.TrimSpace(kept) != ""
}

func validLocations(locations []Location) bool {
	for _, location := range locations {
		if !validFindingPath(location.Path) || !validPlacedRange(location.Path, location.Range) {
			return false
		}
	}
	return true
}

// validFindingPath reports a repo-relative path, "." for the whole tree, in the form fs.FS names paths, within
// maxFindingPathBytes. A "\" is an ordinary byte in a name (DR-4).
func validFindingPath(path string) bool {
	return len(path) <= maxFindingPathBytes && fs.ValidPath(path) && utf8.ValidString(path)
}

// validPlacedRange reports a valid range, or none, and none at all at ".", which names the whole tree and so has no
// lines (consensus panel round 16, Q6).
func validPlacedRange(path string, r *Range) bool {
	return validRange(r) && (path != "." || r == nil)
}

// validRange reports a range of 1-based lines that does not end before it starts, with both columns or neither, and,
// on one line, an end column that is not before its start.
func validRange(r *Range) bool {
	switch {
	case r == nil:
		return true
	case r.StartLine < 1 || r.EndLine < r.StartLine:
		return false
	case r.StartColumn < 0 || r.EndColumn < 0 || (r.StartColumn == 0) != (r.EndColumn == 0):
		return false
	}
	return r.StartLine < r.EndLine || r.EndColumn >= r.StartColumn
}
