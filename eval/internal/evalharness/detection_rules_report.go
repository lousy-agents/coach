package evalharness

const (
	reasonNoRow    = "no fixture row names this rule"
	reasonOnlyMiss = "only known_miss or contested rows name this rule: a documented miss, not an expectation"
)

// ruleReports is one entry for each rule of the CLI contract: the rows that name it across the fixtures and the sources,
// whether they make it covered, and how the run did on it. A rule no row names is reported as not covered, with the
// reason, and does not fail the run.
func ruleReports(t tallies, violations []violation) []detectionRuleReport {
	reports := make([]detectionRuleReport, 0, len(contractRules))
	for _, rule := range contractRules {
		report := detectionRuleReport{RuleID: rule, Source: "-"}
		if tally := t[rule]; tally != nil {
			report.Fire, report.MustNotFire, report.KnownMiss, report.Contested = tally.fire, tally.mustNotFire, tally.knownMiss, tally.contested
			report.Source = tally.sourceLabel()
		}
		report.judge(violations)
		reports = append(reports, report)
	}
	return reports
}
