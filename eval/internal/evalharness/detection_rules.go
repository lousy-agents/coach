package evalharness

import "slices"

// contractRules are the rules of the CLI contract in the order docs/cli-codesignal.md lists them under "## Rule IDs": the
// ten that run without a project policy, then the two a policy adds. They are written out here and not read from Coach, so
// that a rule Coach drops or adds shows as a difference, and a test pins them to the docs.
var contractRules = []string{
	"state.hidden_input_mutation",
	"coupling.tight_constructor_init",
	"structure.constructor_density",
	"structure.pointer_return_density",
	"security.toctou_check_then_act",
	"complexity.max_nesting_depth",
	"complexity.branch_density",
	"coupling.deep_relative_import",
	"complexity.cognitive_complexity",
	"structure.react_component_orchestration_density",
	"architecture.layer_violation",
	"architecture.layer_bypass",
}

func isContractRule(rule string) bool { return slices.Contains(contractRules, rule) }
