package tssetup

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

func prepareCompilerNextAction(readiness *projectreadiness.Result) (projectreadiness.NextAction, bool) {
	if readiness == nil {
		return projectreadiness.NextAction{}, false
	}
	for _, action := range readiness.NextActions {
		if action.Kind == projectreadiness.NextActionPrepareCompiler {
			return action, true
		}
	}
	return projectreadiness.NextAction{}, false
}

// miseChoicesForPrepareCompiler names which of mise_project/mise_global are genuinely offered for action: the verified
// choices projectcheck.Run narrowed it to, which are none when the step is not executable.
func miseChoicesForPrepareCompiler(action projectreadiness.NextAction) []string {
	return filterMiseChoiceKinds(action.Choices)
}

// filterMiseChoiceKinds keeps only the mise origins this flow handles.
// action.Choices may also name a project-package-manager choice from a
// sibling task; that choice is a different installation-choice kind
// entirely, not this flow's concern.
func filterMiseChoiceKinds(choices []string) []string {
	var mise []string
	for _, choice := range choices {
		if choice == tstoolchain.OriginMiseProject || choice == tstoolchain.OriginMiseGlobal {
			mise = append(mise, choice)
		}
	}
	return mise
}
