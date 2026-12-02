package render

import (
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// layerBypassDiagnosticPrefixes are the codes of the phases that only the layer-bypass rule depends on: the call graph,
// the reachability facts and the search over them. Any other project diagnostic (roots, files, backend) leaves every project rule affected.
var layerBypassDiagnosticPrefixes = []string{"project_layer_bypass_", "project_callgraph_", "project_call_unresolved_", "project_reachability_", "ts_reachability_"}

// partialDiagnosticCodes are the causes that stop a walk part way, so the rule ran on what it had read: a budget or a
// discovery that stopped. Every other cause leaves the rule without its input.
var partialDiagnosticCodes = []string{
	"project_file_budget_exceeded",
	"project_root_incomplete",
	"ts_project_root_incomplete",
	"project_root_scope_incomplete",
	"project_callgraph_budget_exceeded",
	"project_layer_bypass_budget_exceeded",
	"project_reachability_budget_exceeded",
	domain.TSGapUnresolvedHandler,
	domain.TSGapDynamicImport,
}

// projectRuleStates splits the project rules a failed phase feeds into those it left unevaluated and those it left
// partly evaluated: a rule is unevaluated if any cause left it without input, and partly evaluated if only budgets cut it.
func projectRuleStates(causes []domain.Diagnostic) (notEvaluated, partlyEvaluated []string) {
	unevaluated, partial := map[string]bool{}, map[string]bool{}
	for _, cause := range causes {
		states := unevaluated
		if slices.Contains(partialDiagnosticCodes, cause.Code) {
			states = partial
		}
		for _, rule := range rulesFedBy(cause.Code) {
			states[rule] = true
		}
	}
	for _, rule := range []string{codesignal.LayerBypassRuleID, codesignal.LayerViolationRuleID} {
		switch {
		case unevaluated[rule]:
			notEvaluated = append(notEvaluated, rule)
		case partial[rule]:
			partlyEvaluated = append(partlyEvaluated, rule)
		}
	}
	return notEvaluated, partlyEvaluated
}

func rulesFedBy(code string) []string {
	if slices.ContainsFunc(layerBypassDiagnosticPrefixes, func(prefix string) bool { return strings.HasPrefix(code, prefix) }) {
		return []string{codesignal.LayerBypassRuleID}
	}
	return []string{codesignal.LayerBypassRuleID, codesignal.LayerViolationRuleID}
}
