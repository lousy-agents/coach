package codesignalcli

import (
	"context"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/domain"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// strictExemptBypassCauses are the diagnostic codes whose incompleteness does not fail --fail-on-incomplete-coverage in this
// release. Each still makes the bypass coverage incomplete everywhere it is reported; only the strict exit decision skips it,
// and the report says so. Route handlers on Express and Fastify apps are not read yet, and a strict gate that failed on them
// would fail every such app.
var strictExemptBypassCauses = []string{domain.TSGapUnresolvedHandler, domain.TSGapStandardLibrary}

// routeFrameworkPackages are the packages whose missing types leave route handlers unread, which the strict flag does not fail
// on in this release. A missing data-layer package such as @prisma/client leaves the data layer unsearched and still fails it.
var routeFrameworkPackages = []string{"express", "fastify"}

func isStrictExemptCause(d domain.Diagnostic) bool {
	if slices.Contains(strictExemptBypassCauses, d.Code) {
		return true
	}
	return d.Code == domain.DiagTSFrameworkTypesUnavailable &&
		slices.ContainsFunc(routeFrameworkPackages, func(pkg string) bool { return strings.HasPrefix(d.Message, "types for "+pkg+" were not available") })
}

// makesBypassIncomplete is whether d is one of the causes evaluateLayerBypass reads as an incomplete bypass phase.
func makesBypassIncomplete(d domain.Diagnostic) bool {
	return domain.IsUnenteredHandlerGap(d) || domain.IsDynamicImportCallGap(d) || domain.IsUnestablishedImportGap(d) || domain.IsUntracedRouteGap(d) ||
		domain.IsUnreadRoutePathGap(d) || domain.IsUnmatchedSinkCallGap(d) || d.Code == domain.DiagTSFrameworkTypesUnavailable
}

// bypassIncompleteOnlyForStrictExemptCauses is whether the bypass phase of a requested search reads incomplete for exempt causes
// alone: the model is complete, the search ran to the end, and every cause that makes the bypass phase incomplete is in
// strictExemptBypassCauses or is a route framework's missing types, with at least one present. Anything else, or anything
// unknown, is false.
func bypassIncompleteOnlyForStrictExemptCauses(model, bypassPhase projectmodel.Coverage) bool {
	if !model.Complete || bypassSearchWasCutShort(bypassPhase.Diagnostics) {
		return false
	}
	exempt := false
	for _, d := range model.Diagnostics {
		if !makesBypassIncomplete(d) {
			continue
		}
		if !isStrictExemptCause(d) {
			return false
		}
		exempt = true
	}
	return exempt
}

// buildTypeScriptLayerBypass is the BuildTypeScriptLayerBypassFromModel seam evaluateLayerBypass calls, so a test can stop
// the real search on its deadline, as buildGoLayerBypass lets a Go test stop it on its budget.
var buildTypeScriptLayerBypass = projectmodel.BuildTypeScriptLayerBypassFromModel

// evaluateLayerBypass folds bypassResult.Coverage into model.Coverage via
// tsBypassCoverageForFold rather than verbatim: BuildTypeScriptLayerBypassFromModel
// folds a routine, per-hop reachability gap into its own Coverage.Complete,
// which is not itself a project-model or requested-bypass failure --
// folding that in unchanged would wrongly degrade an otherwise complete
// layer-violation finding to lifecycle "unknown" over the ordinary shape of
// layered code. A route handler the walk never entered (an inline function, a handler it cannot name, or one resolved through a
// dynamic import) is different, and so is a call through a dynamic import inside a handler it did enter, and a static import in the
// code searched for a handler that names no file and no established module: the search read none of what that handler, call or
// import leads to, so the bypass phase is incomplete, and the same holds for a route-shaped call on a receiver
// the search could not trace, and for a call that looks like a data-layer sink but was not matched as one. So is a framework whose types the search could not see,
// since none of its routes or sinks could be recognised. Its fourth return value is the pre-fold bypass coverage, marked bounded when a call was
// left unfollowed and the search ran to the end. The incomplete-coverage warning is withheld only when such calls are the only
// gap: an unentered handler keeps it, and so does a search cut short.
func (b *tsProjectBackend) evaluateLayerBypass(ctx context.Context, model projectmodel.Model, bypassLayer projectmodel.BypassLayer, configDigest string) ([]codesignal.ProjectChange, []codesignal.Diagnostic, projectmodel.Coverage, projectmodel.Coverage) {
	bypassResult := buildTypeScriptLayerBypass(ctx, model, bypassLayer)
	bypassPhaseCoverage := tsBypassCoverageForFold(model.Coverage, bypassResult.Coverage)
	diagnostics := model.Coverage.Diagnostics
	foldedBypassCoverage := bypassPhaseCoverage
	if projectmodel.TypeScriptUnsearchedHandlerCount(diagnostics)+projectmodel.TypeScriptDynamicImportCallGapCount(diagnostics)+
		projectmodel.TypeScriptUntracedRouteCallCount(diagnostics)+projectmodel.TypeScriptUnreadRoutePathCount(diagnostics)+
		projectmodel.TypeScriptUnmatchedSinkCallCount(diagnostics)+projectmodel.TypeScriptUnestablishedImportCount(diagnostics) > 0 ||
		projectmodel.TypeScriptFrameworkTypesUnavailable(diagnostics) || projectmodel.TypeScriptNoRouteSources(diagnostics) {
		bypassPhaseCoverage.Complete = false
	}
	bounded := bypassPhaseCoverage.Complete && projectmodel.TypeScriptReachabilityHasLocalCallGap(diagnostics)
	evaluated := bypassResult
	if bounded && projectmodel.TypeScriptReachabilityLocalCallGapsOnly(diagnostics) {
		evaluated.Coverage.Complete = true
	}
	bypassChanges, bypassDiagnostics := codesignal.EvaluateTypeScriptLayerBypass(evaluated, tsBypassRuleVersion, tsBypassBackendVersion, configDigest)
	coverage := combineProjectCoverage(model.Coverage, bypassCoverageForFold(foldedBypassCoverage))
	if bounded {
		bypassPhaseCoverage.Phase = codesignal.BypassPhaseBounded
	}
	return bypassChanges, bypassDiagnostics, coverage, bypassPhaseCoverage
}
