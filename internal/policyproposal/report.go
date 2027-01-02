package policyproposal

import "slices"

// goFileRules are the rules a scan applies to Go files with no policy.
var goFileRules = []string{
	"complexity.branch_density",
	"complexity.cognitive_complexity",
	"complexity.max_nesting_depth",
	"coupling.tight_constructor_init",
	"security.toctou_check_then_act",
	"state.hidden_input_mutation",
	"structure.constructor_density",
	"structure.pointer_return_density",
}

// typeScriptFileRules are the rules a scan applies to TypeScript files with no policy.
var typeScriptFileRules = slices.Sorted(slices.Values(append([]string{
	"coupling.deep_relative_import",
	"structure.react_component_orchestration_density",
}, goFileRules...)))

func fileRulesFor(language string) []string {
	if language == languageTypeScript {
		return typeScriptFileRules
	}
	return goFileRules
}

// Verification is what a scan of the proposal would find.
type Verification struct {
	Complete bool
	// Causes say why the analysis is incomplete, empty when it is complete.
	Causes   []string
	Findings []Finding
}

// Finding is an import the analyzed code already has against a proposed rule.
type Finding struct {
	RuleID string
	Path   string
	Line   int
	From   string
	To     string
}
