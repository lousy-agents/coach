package projectcheck

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// restrictPrepareCompilerChoices narrows prepare_compiler to the installation choices that are verified: a step with
// no verified choice has nothing to run, so it stays in the report as an instruction with Executable false instead of
// promising a command that would set nothing up.
func restrictPrepareCompilerChoices(actions []projectreadiness.NextAction, verified []string) []projectreadiness.NextAction {
	restricted := make([]projectreadiness.NextAction, 0, len(actions))
	for _, action := range actions {
		if action.Kind == projectreadiness.NextActionPrepareCompiler {
			action.Choices = append([]string(nil), verified...)
			action.Executable = len(verified) > 0
		}
		restricted = append(restricted, action)
	}
	return restricted
}

func nextActionForCheck(kind string, check projectreadiness.Check) projectreadiness.NextAction {
	action := projectreadiness.NextAction{Kind: kind, Executable: projectreadiness.NextActionExecutable(kind)}
	switch kind {
	case projectreadiness.NextActionInstallSupportedRuntime:
		action.RuntimeKind = tstoolchain.NodeCheckKind
		action.Supported = tstoolchain.SupportedNodeMajorsCopy()
		action.Detail = tstoolchain.NodeRuntimeRemedy(policyref.Ref{})
		if check.Code == projectreadiness.GapNodeUnsupported {
			action.FoundVersion = check.Version
		}
	case projectreadiness.NextActionRepairRuntimeProbe:
		action.RuntimeKind = tstoolchain.NodeCheckKind
		action.Detail = check.Detail
	case projectreadiness.NextActionPrepareCompiler:
		action.Supported = tstoolchain.SupportedTypescriptVersionsCopy()
		action.FoundVersion = check.FoundVersion
		if tstoolchain.CarriesUnsupportedGuidance(check) {
			action.Detail = check.Detail
		}
	case projectreadiness.NextActionResolvePackageManager:
		action.PackageManagerKind = check.Kind
		action.FoundVersion = check.FoundVersion
	}
	return action
}
