package evalharness

import "github.com/lousy-agents/coach/eval/internal/evalmanifest"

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
