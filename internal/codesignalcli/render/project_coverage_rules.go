package render

import (
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
)

// projectRuleStates splits the project rules a failed phase feeds into those it left unevaluated and those it left
// partly evaluated: a rule is unevaluated if any cause left it without input, and partly evaluated if only budgets cut it.
// Which rules a cause feeds is codesignal's cause table.
func projectRuleStates(causes []domain.Diagnostic) (notEvaluated, partlyEvaluated []string) {
	unevaluated, partial := map[string]bool{}, map[string]bool{}
	for _, cause := range causes {
		states := unevaluated
		if codesignal.ProjectCauseStopsPartWay(cause.Code) {
			states = partial
		}
		for _, rule := range codesignal.ProjectCauseRules(cause.Code) {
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
