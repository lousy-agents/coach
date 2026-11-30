package evalharness

import (
	"fmt"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// unexpectedViolations judges each finding that no fire row names by the other row at its place, if any: a contested row
// asserts nothing, a must_not_fire row must not fire, and a known_miss row that fires says to promote the row.
func (f detectionFixture) unexpectedViolations(unexpected []observedFinding) []violation {
	others := f.otherRows()
	var found []violation
	for _, finding := range unexpected {
		if one, ok := unexpectedViolation(finding, others[finding.key()]); ok {
			found = append(found, one)
		}
	}
	return found
}

func unexpectedViolation(finding observedFinding, other evalmanifest.Expect) (violation, bool) {
	where := fmt.Sprintf("%s at %s (%s)", finding.RuleID, finding.Path, finding.Subject)
	switch other {
	case evalmanifest.Contested:
		return violation{}, false
	case evalmanifest.MustNotFire:
		return violation{finding.RuleID, violationMustNot, "a must_not_fire row fires: " + where}, true
	case evalmanifest.KnownMiss:
		return violation{finding.RuleID, violationPromote, "a known_miss row fires, so promote the row: " + where}, true
	}
	return violation{finding.RuleID, violationUnexpected, "unexpected " + where}, true
}
