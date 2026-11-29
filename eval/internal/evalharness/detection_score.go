package evalharness

import (
	"fmt"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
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

// fireFindings are the fire rows of a fixture as expected findings: each must be reported on the mutated tree, with the
// count, confidence and advice it states and nothing it does not state.
func (f detectionFixture) fireFindings() []expectedFinding {
	var expected []expectedFinding
	for _, row := range f.rows {
		if row.Expect == evalmanifest.Fire {
			expected = append(expected, expectedFinding{
				RuleID: row.RuleID, Path: row.Path, Subject: subjectOf(row), Count: row.Count,
				Confidence: row.Confidence, Recommendation: row.Recommendation, Basis: row.Basis,
			})
		}
	}
	return expected
}

func subjectOf(row evalmanifest.Row) string {
	if row.Subject == nil {
		return ""
	}
	return *row.Subject
}

// otherRows are the rows of a fixture that are not fire rows, by the place they name.
func (f detectionFixture) otherRows() map[findingKey]evalmanifest.Expect {
	rows := map[findingKey]evalmanifest.Expect{}
	for _, row := range f.rows {
		if row.Expect != evalmanifest.Fire {
			rows[findingKey{row.RuleID, row.Path, subjectOf(row)}] = row.Expect
		}
	}
	return rows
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
		finding := mismatch.finding
		found = append(found, violation{finding.RuleID, violationCount, fmt.Sprintf("%s at %s (%s): expected %d, got %d", finding.RuleID, finding.Path, finding.Subject, *finding.Count, mismatch.got)})
	}
	found = append(found, f.attributeViolations(expected, mutated)...)
	return append(found, f.unexpectedViolations(unexpected)...)
}

func (f detectionFixture) attributeViolations(expected []expectedFinding, mutated []observedFinding) []violation {
	var found []violation
	for _, finding := range expected {
		for _, signal := range reportedFor(finding, mutated) {
			for _, line := range finding.attributeLines(signal) {
				found = append(found, violation{finding.RuleID, violationAttribute, line})
			}
		}
	}
	return found
}

// unexpectedViolations judges each finding that no fire row names by the other row at its place, if any.
func (f detectionFixture) unexpectedViolations(unexpected []observedFinding) []violation {
	others := f.otherRows()
	var found []violation
	for _, finding := range unexpected {
		where := fmt.Sprintf("%s at %s (%s)", finding.RuleID, finding.Path, finding.Subject)
		switch others[finding.key()] {
		case evalmanifest.Contested:
		case evalmanifest.MustNotFire:
			found = append(found, violation{finding.RuleID, violationMustNot, "a must_not_fire row fires: " + where})
		case evalmanifest.KnownMiss:
			found = append(found, violation{finding.RuleID, violationPromote, "a known_miss row fires, so promote the row: " + where})
		default:
			found = append(found, violation{finding.RuleID, violationUnexpected, "unexpected " + where})
		}
	}
	return found
}

// withoutFindingsOf drops from findings those at a place base also reports.
func withoutFindingsOf(base, findings []observedFinding) []observedFinding {
	known := map[findingKey]bool{}
	for _, finding := range base {
		known[finding.key()] = true
	}
	var kept []observedFinding
	for _, finding := range findings {
		if !known[finding.key()] {
			kept = append(kept, finding)
		}
	}
	return kept
}
