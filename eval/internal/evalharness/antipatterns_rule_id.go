package evalharness

import "fmt"

// ruleIDProblem refuses a rule_id on a covered fixture, whose expected findings name their rules, and one that is none of the twelve rules.
func (a antipattern) ruleIDProblem() error {
	switch {
	case a.RuleID == "":
		return nil
	case a.Status != statusNotCovered:
		return fmt.Errorf("rule_id is for a known miss (status not_covered); a covered fixture names its rules in its expected findings")
	case !isContractRule(a.RuleID):
		return fmt.Errorf("rule_id %s is not a rule of the CLI contract", a.RuleID)
	}
	return nil
}

func (a antipattern) variantProblem() error {
	switch {
	case a.isFire() && (a.written["bad"] || a.written["good"]):
		return fmt.Errorf("expect.json has a fire variant beside a bad or a good one; a fixture is fire or bad and good")
	case a.isFire() && a.Status != statusCovered:
		return fmt.Errorf("a fire fixture must be covered: a finding it cannot expect is a known miss, which has a bad variant that is silent")
	case a.isFire() && len(a.Expect.Fire) == 0:
		return fmt.Errorf("a fire fixture must expect at least one finding on its fire variant")
	case !a.isFire() && a.Status == statusCovered && len(a.Expect.Bad) == 0:
		return fmt.Errorf("a covered fixture must expect at least one finding on its bad variant")
	}
	return nil
}
