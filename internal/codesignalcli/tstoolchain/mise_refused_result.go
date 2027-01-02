package tstoolchain

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/invocation"
	"github.com/lousy-agents/coach/internal/codesignalcli/policyref"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

// WithRefusedMise puts the refusal of the mise on PATH, ending with the check to rerun, into the wording of a result that
// would otherwise tell the user to pin TypeScript with that mise, and into the mise scopes' own actions.
func WithRefusedMise(result projectreadiness.Result, policy policyref.Ref) projectreadiness.Result {
	version := RefusedMiseVersion(result.MiseChoices)
	if version == "" {
		return result
	}
	command := invocation.Command{Mode: invocation.CheckProject, Policy: policy}.Phrase("")
	detail, replaced := RefusedMiseGuidance(result.Checks.Compiler.Detail, version, command)
	result.Checks.Compiler.Detail = detail
	wayOut := ""
	if !replaced {
		wayOut = MiseRefusal(version, command)
	}
	for i, action := range result.NextActions {
		switch {
		case action.Kind == projectreadiness.NextActionPrepareCompiler && replaced:
			result.NextActions[i].Detail = detail
		case action.PackageManagerKind == OriginMiseProject:
			result.NextActions[i].Detail = refusedMiseScopeDetail(version, "this project's mise config", wayOut)
		case action.PackageManagerKind == OriginMiseGlobal:
			result.NextActions[i].Detail = refusedMiseScopeDetail(version, "your global mise config", wayOut)
		}
	}
	return result
}
