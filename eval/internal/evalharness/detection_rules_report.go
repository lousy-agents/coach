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
			report.count(fixture, rule)
		}
		report.judge(violations)
		reports = append(reports, report)
	}
	return reports
}

func (r *detectionRuleReport) count(fixture detectionFixture, rule string) {
	for _, row := range fixture.rows {
		if row.RuleID != rule {
			continue
		}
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

// judge sets the status of the rule from its rows, and the result from the violations about it.
func (r *detectionRuleReport) judge(violations []violation) {
	switch {
	case r.Fire+r.MustNotFire > 0:
		r.Status, r.Result = ruleCovered, detectionPass
	case r.KnownMiss+r.Contested > 0:
		r.Status, r.Reason = ruleKnownMiss, reasonOnlyMiss
		if r.KnownMiss > 0 {
			r.Result = detectionMiss
		}
	default:
		r.Status, r.Reason = ruleNotCovered, reasonNoRow
	}
	for _, found := range violations {
		if found.rule == r.RuleID {
			r.Result = detectionFail
			if found.kind == violationPromote {
				r.Result = detectionNowCovered
			}
		}
	}
}
