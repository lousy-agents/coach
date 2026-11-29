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
