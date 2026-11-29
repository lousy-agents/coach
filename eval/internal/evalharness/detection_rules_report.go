package evalharness

import "github.com/lousy-agents/coach/eval/internal/evalmanifest"

const (
	reasonNoRow    = "no fixture row names this rule"
	reasonOnlyMiss = "only known_miss or contested rows name this rule: a documented miss, not an expectation"
)

// ruleReports is one entry for each rule of the CLI contract: the rows that name it across the fixtures, whether they make
// it covered, and how the run did on it. A rule no row names is reported as not covered, with the reason, and does not fail the run.
func ruleReports(fixtures []detectionFixture, violations []violation) []detectionRuleReport {
	reports := make([]detectionRuleReport, 0, len(contractRules))
	for _, rule := range contractRules {
		report := detectionRuleReport{RuleID: rule}
		for _, fixture := range fixtures {
			report.count(fixture.rowsOf(rule))
		}
		report.judge(violations)
		reports = append(reports, report)
	}
	return reports
}

// rowsOf are the rows of a fixture that name a rule.
func (f detectionFixture) rowsOf(rule string) []evalmanifest.Row {
	var rows []evalmanifest.Row
	for _, row := range f.rows {
		if row.RuleID == rule {
			rows = append(rows, row)
		}
	}
	return rows
}

func (r *detectionRuleReport) count(rows []evalmanifest.Row) {
	for _, row := range rows {
		switch row.Expect {
		case evalmanifest.Fire:
			r.Fire++
		case evalmanifest.MustNotFire:
			r.MustNotFire++
		case evalmanifest.KnownMiss:
			r.KnownMiss++
		case evalmanifest.Contested:
			r.Contested++
		}
	}
}
