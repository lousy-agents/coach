package evalharness

import (
	"fmt"
)

// The kinds of violation of a fixture's rows.
const (
	violationMissing    = "missing"
	violationUnexpected = "unexpected"
	violationCount      = "count"
	violationAttribute  = "attribute"
	violationMustNot    = "must_not_fire"
	violationPromote    = "promote"
)

// violation is one way the mutated tree of a fixture does not match its rows, with the rule it is about.
type violation struct {
	rule, kind, text string
}

// violations judges the findings on the mutated tree against the rows: every fire row present, nothing outside the
// declared rows, no must_not_fire row or known_miss row reported, and a contested row asserting nothing. A finding that
// coach already reported on the base tree is the base's (coach_base_fp), not the mutation's, and is not judged.
func (f detectionFixture) violations(base, mutated []observedFinding) []violation {
	expected := f.fireFindings()
	missing, unexpected, miscounted := difference(expected, mutated)
	unexpected = withoutFindingsOf(base, unexpected)
	var found []violation
	for _, finding := range missing {
		found = append(found, violation{finding.RuleID, violationMissing, fmt.Sprintf("missing %s at %s (%s)", finding.RuleID, finding.Path, finding.Subject)})
	}
	for _, mismatch := range miscounted {
		found = append(found, mismatch.violation())
	}
	found = append(found, attributeViolations(expected, mutated)...)
	return append(found, f.unexpectedViolations(unexpected)...)
}

func (m countMismatch) violation() violation {
	finding := m.finding
	return violation{finding.RuleID, violationCount, fmt.Sprintf("%s at %s (%s): expected %d, got %d", finding.RuleID, finding.Path, finding.Subject, *finding.Count, m.got)}
}

func attributeViolations(expected []expectedFinding, mutated []observedFinding) []violation {
	var found []violation
	for _, finding := range expected {
		found = append(found, attributeViolationsOf(finding, mutated)...)
	}
	return found
}

func attributeViolationsOf(finding expectedFinding, mutated []observedFinding) []violation {
	var found []violation
	for _, line := range attributeMismatches([]expectedFinding{finding}, mutated) {
		found = append(found, violation{finding.RuleID, violationAttribute, line})
	}
	return found
}
