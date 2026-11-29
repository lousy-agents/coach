package evalharness

import (
	"fmt"
	"sort"
	"strings"
)

// add records one fixture's result: its commits, what coach reported on each tree, and whether its rows held.
func (t *detectionTable) add(fixture detectionFixture, run detectionRun, found []violation) {
	baseFP := baseFindings(run.base)
	report := detectionFixtureReport{
		ID: fixture.id, Source: sourceSeeded, Language: fixture.language, BaseSHA: run.baseSHA, MutatedSHA: run.mutatedSHA,
		Result: detectionPass, BaseFP: &baseFP, Mutated: nonNil(run.mutated),
	}
	if len(found) > 0 {
		report.Result, report.Detail = detectionFail, describeViolations(found)
		t.Summary.Fail++
	} else {
		t.Summary.Pass++
	}
	t.Fixtures = append(t.Fixtures, report)
}

// baseFindings is what coach reported on a base tree, as rule|path|subject. The base of a program is kept when coach
// reports something on it, and the finding is recorded as coach_base_fp (design section 6); it does not fail the run.
func baseFindings(base []observedFinding) []string {
	found := []string{}
	for _, finding := range base {
		found = append(found, fmt.Sprintf("%s|%s|%s", finding.RuleID, finding.Path, finding.Subject))
	}
	return found
}

func describeViolations(found []violation) string {
	parts := make([]string, 0, len(found))
	for _, one := range found {
		parts = append(parts, one.text)
	}
	sort.Strings(parts)
	return strings.Join(parts, "; ")
}

// summarise counts the rules that have an expectation, and lists the others, which are not covered or are documented misses.
func (t *detectionTable) summarise() {
	t.Summary.RulesNotCovered = []string{}
	for _, rule := range t.Rules {
		if rule.Status == ruleCovered {
			t.Summary.RulesCovered++
		} else {
			t.Summary.RulesNotCovered = append(t.Summary.RulesNotCovered, rule.RuleID)
		}
	}
}

// addPack records a pack fixture's result: a covered fixture counts as a pass or a fail, and a known miss as neither.
func (t *detectionTable) addPack(entry detectionFixtureReport, covered bool) {
	t.Fixtures = append(t.Fixtures, entry)
	switch {
	case entry.Result == detectionFail:
		t.Summary.Fail++
	case covered:
		t.Summary.Pass++
	}
}

// listWithoutRule lists a known miss whose fixture names no rule, with the reason it is one: its note, or else its source.
func (t *detectionTable) listWithoutRule(fixture antipattern) {
	if fixture.Status != statusNotCovered || fixture.RuleID != "" {
		return
	}
	reason := fixture.Note
	if reason == "" {
		reason = fixture.Source
	}
	t.WithoutRule = append(t.WithoutRule, noRuleEntry{ID: fixture.ID, Reason: reason})
}
