package projectcheck

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/invocation"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
	"github.com/lousy-agents/coach/internal/codesignalcli/tstoolchain"
)

// withRefusedMise puts the refusal of the mise on PATH, ending with the check to rerun, into the wording of a result that
// would otherwise tell the user to pin TypeScript with that mise, and into the mise scopes' own actions.
func withRefusedMise(result projectreadiness.Result, rerun invocation.Command) projectreadiness.Result {
	version := tstoolchain.RefusedMiseVersion(result.MiseChoices)
	if version == "" {
		return result
	}
	command := rerun.Phrase("")
	detail, replaced := tstoolchain.RefusedMiseGuidance(result.Checks.Compiler.Detail, version, command)
	result.Checks.Compiler.Detail = detail
	wayOut := ""
	if !replaced {
		wayOut = tstoolchain.MiseRefusal(version, command)
	}
	for i, action := range result.NextActions {
		switch {
		case action.Kind == projectreadiness.NextActionPrepareCompiler && replaced:
			result.NextActions[i].Detail = detail
		case action.PackageManagerKind == tstoolchain.OriginMiseProject && action.Detail == refusedScopeMarker:
			result.NextActions[i].Detail = tstoolchain.RefusedMiseScopeDetail(version, "this project's mise config", wayOut)
		case action.PackageManagerKind == tstoolchain.OriginMiseGlobal && action.Detail == refusedScopeMarker:
			result.NextActions[i].Detail = tstoolchain.RefusedMiseScopeDetail(version, "your global mise config", wayOut)
		}
	}
	return result
}

// refusedScopeMarker holds the place of a refused mise scope's detail until the command to rerun is known.
const refusedScopeMarker = "mise_version_unsupported"
