package codesignalcli

import (
	"context"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// evaluateLayerBypass folds bypassResult.Coverage into model.Coverage via
// tsBypassCoverageForFold rather than verbatim: BuildTypeScriptLayerBypassFromModel
// folds a routine, per-hop reachability gap into its own Coverage.Complete,
// which is not itself a project-model or requested-bypass failure --
// folding that in unchanged would wrongly degrade an otherwise complete
// layer-violation finding to lifecycle "unknown" over the ordinary shape of
// layered code. A route handler the walk never entered (an inline function, a handler it cannot name, or one resolved through a
// dynamic import) is different, and so is a call through a dynamic import inside a handler it did enter: the search read none of
// what that handler or call leads to, so the bypass phase is incomplete, and the same holds for a route-shaped call on a receiver
// the search could not trace, and for a call that looks like a data-layer sink but was not matched as one. So is a framework whose types the search could not see,
// since none of its routes or sinks could be recognised. Its fourth return value is the pre-fold bypass coverage, marked bounded when a call was
// left unfollowed and the search ran to the end. The incomplete-coverage warning is withheld only when such calls are the only
// gap: an unentered handler keeps it, and so does a search cut short.
func (b *tsProjectBackend) evaluateLayerBypass(ctx context.Context, model projectmodel.Model, bypassLayer projectmodel.BypassLayer, configDigest string) ([]codesignal.ProjectChange, []codesignal.Diagnostic, projectmodel.Coverage, projectmodel.Coverage) {
	bypassResult := projectmodel.BuildTypeScriptLayerBypassFromModel(ctx, model, bypassLayer)
	bypassPhaseCoverage := tsBypassCoverageForFold(model.Coverage, bypassResult.Coverage)
	diagnostics := model.Coverage.Diagnostics
	foldedBypassCoverage := bypassPhaseCoverage
	if projectmodel.TypeScriptUnsearchedHandlerCount(diagnostics)+projectmodel.TypeScriptDynamicImportCallGapCount(diagnostics)+
		projectmodel.TypeScriptUntracedRouteCallCount(diagnostics)+projectmodel.TypeScriptUnreadRoutePathCount(diagnostics)+
		projectmodel.TypeScriptUnmatchedSinkCallCount(diagnostics) > 0 ||
		projectmodel.TypeScriptFrameworkTypesUnavailable(diagnostics) || projectmodel.TypeScriptNoRouteSources(diagnostics) {
		bypassPhaseCoverage.Complete = false
	}
	bounded := bypassPhaseCoverage.Complete && projectmodel.TypeScriptReachabilityHasLocalCallGap(diagnostics)
	evaluated := bypassResult
	if bounded && projectmodel.TypeScriptReachabilityLocalCallGapsOnly(diagnostics) {
		evaluated.Coverage.Complete = true
	}
	bypassChanges, bypassDiagnostics := codesignal.EvaluateTypeScriptLayerBypass(evaluated, tsBypassRuleVersion, tsBypassBackendVersion, configDigest)
	coverage := combineProjectCoverage(model.Coverage, foldedBypassCoverage)
	if bounded {
		bypassPhaseCoverage.Phase = codesignal.BypassPhaseBounded
	}
	return bypassChanges, bypassDiagnostics, coverage, bypassPhaseCoverage
}
