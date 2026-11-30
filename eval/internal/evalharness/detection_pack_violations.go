package evalharness

import (
	"fmt"
	"slices"
)

// packViolations is what a pack fixture's variants say about its rules: a variant that failed fails each rule it expects
// or reported, and a known miss that now fires marks its rule as now covered, which eval-antipatterns reports and does not fail.
func packViolations(fixture antipattern, report fixtureReport) []violation {
	var found []violation
	for _, variant := range report.variants() {
		switch {
		case !variant.report.ok:
			found = append(found, failedVariantViolations(report.ID, variant)...)
		case variant.report.Result == resultNowCovered && fixture.RuleID != "":
			found = append(found, violation{fixture.RuleID, violationPromote, fmt.Sprintf("known miss %s now fires: promote the row", report.ID)})
		}
	}
	return found
}

func failedVariantViolations(id string, variant namedVariant) []violation {
	var found []violation
	for _, rule := range variantRules(variant.report) {
		found = append(found, violation{rule, violationUnexpected, fmt.Sprintf("FAIL %s %s: %s", id, variant.name, variant.report.Detail)})
	}
	return found
}

// variantRules is the distinct rules a variant expected or reported.
func variantRules(report *variantReport) []string {
	rules := rulesOf(report.Expected)
	for _, finding := range report.Actual {
		if !slices.Contains(rules, finding.RuleID) {
			rules = append(rules, finding.RuleID)
		}
	}
	return rules
}
