package evalharness

import (
	"slices"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// addPack counts the rows of a pack fixture. Each expected finding of a covered fixture's bad, fire or good variant is a
// fire row (design section 11), and a good variant that expects nothing is a nothing-may-fire row for each rule the fixture's
// other variant expects. A known miss counts as a known_miss row only for the rule it names.
func (t tallies) addPack(fixture antipattern) {
	if fixture.Status == statusNotCovered {
		if fixture.RuleID != "" {
			t.add(fixture.RuleID, sourcePack, evalmanifest.KnownMiss)
		}
		return
	}
	for _, finding := range slices.Concat(fixture.Expect.Bad, fixture.Expect.Good, fixture.Expect.Fire) {
		t.add(finding.RuleID, sourcePack, evalmanifest.Fire)
	}
	if len(fixture.Expect.Good) > 0 || fixture.isFire() {
		return
	}
	for _, rule := range rulesOf(fixture.Expect.Bad) {
		t.add(rule, sourcePack, evalmanifest.MustNotFire)
	}
}

// rulesOf is the distinct rules of expected findings, in order.
func rulesOf(findings []expectedFinding) []string {
	var rules []string
	for _, finding := range findings {
		if !slices.Contains(rules, finding.RuleID) {
			rules = append(rules, finding.RuleID)
		}
	}
	return rules
}
