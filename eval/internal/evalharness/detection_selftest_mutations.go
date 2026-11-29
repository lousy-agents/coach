package evalharness

import "fmt"

// outsideOverrideSurface are the rules of the contract that the eval override cannot touch: a policy decides them, not a
// compiled threshold, so no mutation can turn their row red (pkg/codesignal/rule_override_validation_eval.go).
var outsideOverrideSurface = []string{"architecture.layer_violation", "architecture.layer_bypass"}

// loweredThresholds are the overridable thresholds of a rule, each lowered to a value at which a committed fixture's
// good variant fires, so that the rule's row goes red. A threshold that flips no committed fixture is not listed: the
// mutation would leave the row green and say nothing about the detector.
var loweredThresholds = map[string]struct {
	key   string
	value int
}{
	"complexity.max_nesting_depth":     {"complexity.max_nesting_depth", 2},
	"complexity.branch_density":        {"complexity.branch_density", 3},
	"complexity.cognitive_complexity":  {"complexity.cognitive_complexity", 3},
	"structure.constructor_density":    {"structure.constructor_density", 1},
	"structure.pointer_return_density": {"structure.pointer_return_density", 1},
}

// selftestMutation is one change to the compiled rules that the rule's own row must notice.
type selftestMutation struct {
	name     string
	ruleID   string
	override string
}

// mutationsOf are the mutations of one rule: its disable and, where a committed fixture flips, its lowered threshold.
func mutationsOf(ruleID string) []selftestMutation {
	mutations := []selftestMutation{{
		name: "disable " + ruleID, ruleID: ruleID, override: fmt.Sprintf(`{"disable":[%q]}`, ruleID),
	}}
	if lowered, ok := loweredThresholds[ruleID]; ok {
		mutations = append(mutations, selftestMutation{
			name: fmt.Sprintf("lower %s to %d", lowered.key, lowered.value), ruleID: ruleID,
			override: fmt.Sprintf(`{"thresholds":{%q:%d}}`, lowered.key, lowered.value),
		})
	}
	return mutations
}
