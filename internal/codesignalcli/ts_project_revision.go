package codesignalcli

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/revisionfs"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// tsRevisionEvaluation is what evaluateRevision observes at one revision.
type tsRevisionEvaluation struct {
	changes     []codesignal.ProjectChange
	facts       []codesignal.ProjectFact
	diagnostics []codesignal.Diagnostic
	coverage    projectmodel.Coverage
	scope       *projectmodel.ProjectScope
	phases      tsPhaseCoverage
}

// evaluateRevision builds a TypeScript project model at revision ONCE and
// derives every observation from that single Model: layer violations
// (always), layer bypass (only when hasBypassLayer, see
// evaluateLayerBypass), and possible-call-reachability ProjectFacts
// (always) -- reachability's own Coverage never folds into the returned
// Coverage, so a routine reachability gap alone stays visible only through
// model.Coverage.Diagnostics and the returned facts, never degrading an
// otherwise complete layer finding.
func (b *tsProjectBackend) evaluateRevision(ctx context.Context, open SnapshotOpener, dir, revision string, runtime *tsRuntime, roots []string, policy codesignal.LayerPolicy, bypassLayer projectmodel.BypassLayer, hasBypassLayer bool, configDigest string, testOnly func(path string) bool, includesTests bool) (tsRevisionEvaluation, error) {
	snapshot, err := open(dir, revision)
	if err != nil {
		return tsRevisionEvaluation{}, fmt.Errorf("coach: building TypeScript snapshot at revision %q: %w", revision, err)
	}
	defer revisionfs.Release(snapshot)

	model, err := projectmodel.BuildTypeScriptModelViaSidecar(ctx, snapshot, projectmodel.SnapshotMeta{
		Revision:     revision,
		ConfigDigest: configDigest,
	}, projectmodel.TSSidecarOptions{
		BinaryPath:    runtime.ExecPath,
		Args:          runtime.ExecArgs,
		Dir:           runtime.AnalyzerDir,
		Path:          filepath.Dir(runtime.ExecPath),
		Roots:         roots,
		Timeout:       tsSidecarWallTime,
		Budgets:       tsProjectBudgets,
		TestOnly:      testOnly,
		IncludesTests: includesTests,
	})
	if err != nil {
		return tsRevisionEvaluation{}, fmt.Errorf("coach: building TypeScript project model at revision %q: %w", revision, err)
	}

	model = projectmodel.ModelInScope(model, testOnly, includesTests)
	policy.TestOnly = testOnly

	resolved, hasScope, err := revisionProjectScope(model, roots, policy, revision)
	if err != nil {
		return tsRevisionEvaluation{}, err
	}
	var scope *projectmodel.ProjectScope
	if hasScope {
		scope = &resolved
	}

	model.Coverage.Diagnostics = append(model.Coverage.Diagnostics, projectmodel.LayerSourceGapDiagnostics(model, projectScopePolicyFromConfig(roots, policy), testOnly)...)

	changes, diagnostics := codesignal.EvaluateTypeScriptLayerViolations(model, policy, tsLayerRuleVersion, tsLayerBackendVersion, configDigest)
	modelCoverage := model.Coverage
	coverage := modelCoverage
	bypassPhaseCoverage := projectmodel.Coverage{Phase: tsBypassPhaseNotRequested, Complete: true}

	if hasBypassLayer {
		var bypassChanges []codesignal.ProjectChange
		var bypassDiagnostics []codesignal.Diagnostic
		bypassChanges, bypassDiagnostics, coverage, bypassPhaseCoverage = b.evaluateLayerBypass(ctx, model, bypassLayer, configDigest)
		changes = append(changes, bypassChanges...)
		diagnostics = append(diagnostics, bypassDiagnostics...)
	}

	reachability := projectmodel.BuildTypeScriptReachabilityFromModel(model)
	facts := codesignal.ReachabilityProjectFacts(reachability, "typescript")

	phases := tsPhaseCoverage{
		model:        modelCoverage,
		bypass:       bypassPhaseCoverage,
		reachability: reachability.Coverage,
	}

	return tsRevisionEvaluation{
		changes:     changes,
		facts:       facts,
		diagnostics: diagnostics,
		coverage:    coverage,
		scope:       scope,
		phases:      phases,
	}, nil
}

// evaluateLayerBypass folds bypassResult.Coverage into model.Coverage via
// tsBypassCoverageForFold rather than verbatim: BuildTypeScriptLayerBypassFromModel
// folds a routine, per-hop reachability gap into its own Coverage.Complete,
// which is not itself a project-model or requested-bypass failure --
// folding that in unchanged would wrongly degrade an otherwise complete
// layer-violation finding to lifecycle "unknown" over the ordinary shape of
// layered code. A route handler the walk never entered (an inline function) is different: the search read nothing of its body,
// so the bypass phase is incomplete. Its fourth return value is the pre-fold bypass coverage, marked bounded when a call was
// left unfollowed and the search ran to the end. The incomplete-coverage warning is withheld only when such calls are the only
// gap: an unentered handler keeps it, and so does a search cut short.
func (b *tsProjectBackend) evaluateLayerBypass(ctx context.Context, model projectmodel.Model, bypassLayer projectmodel.BypassLayer, configDigest string) ([]codesignal.ProjectChange, []codesignal.Diagnostic, projectmodel.Coverage, projectmodel.Coverage) {
	bypassResult := projectmodel.BuildTypeScriptLayerBypassFromModel(ctx, model, bypassLayer)
	bypassPhaseCoverage := tsBypassCoverageForFold(model.Coverage, bypassResult.Coverage)
	diagnostics := model.Coverage.Diagnostics
	if projectmodel.TypeScriptUnsearchedHandlerCount(diagnostics) > 0 {
		bypassPhaseCoverage.Complete = false
	}
	bounded := bypassPhaseCoverage.Complete && projectmodel.TypeScriptReachabilityHasLocalCallGap(diagnostics)
	evaluated := bypassResult
	if bounded && projectmodel.TypeScriptReachabilityLocalCallGapsOnly(diagnostics) {
		evaluated.Coverage.Complete = true
	}
	bypassChanges, bypassDiagnostics := codesignal.EvaluateTypeScriptLayerBypass(evaluated, tsBypassRuleVersion, tsBypassBackendVersion, configDigest)
	coverage := combineProjectCoverage(model.Coverage, bypassPhaseCoverage)
	if bounded {
		bypassPhaseCoverage.Phase = codesignal.BypassPhaseBounded
	}
	return bypassChanges, bypassDiagnostics, coverage, bypassPhaseCoverage
}

// tsPhaseCoverage groups the three independent per-phase Coverage
// observations evaluateRevision derives from one analyzer response, carried
// onto ProjectBackendResult's Head/Base*Coverage fields.
type tsPhaseCoverage struct {
	model        projectmodel.Coverage
	bypass       projectmodel.Coverage
	reachability projectmodel.Coverage
}

// projectScopePolicyFromConfig translates roots (config.Roots) and policy
// (already built by layerPolicyFromConfig) into the
// projectmodel.ProjectScopePolicy ProjectScopeFromModel expects. It shares
// roots/policy with the sidecar request and layer-violation evaluation
// above rather than re-reading config, so project_scope's own root/layer
// selection can never diverge from what the rest of evaluateRevision used
// for this same analyzer response.
func projectScopePolicyFromConfig(roots []string, policy codesignal.LayerPolicy) projectmodel.ProjectScopePolicy {
	layers := make([]projectmodel.ProjectScopePolicyLayer, len(policy.Layers))
	for i, layer := range policy.Layers {
		layers[i] = projectmodel.ProjectScopePolicyLayer{Name: layer.Name, Prefixes: layer.Prefixes}
	}
	return projectmodel.ProjectScopePolicy{Roots: roots, Layers: layers}
}

// revisionProjectScope maps one analyzer response onto ProjectScope.
//
// Total absence (zero RootScopes entries) is a soft-skip to a nil project
// scope, because it is the pre-existing crashed/unavailable-analyzer degrade
// (projectmodel.DiagBackendUnavailable) already reported via
// HeadCoverage/BaseCoverage -- ProjectScopeFromModel would reject every
// policy root as unmatched in that case, which is not a distinct
// project_scope failure and must not turn an already-reported, gracefully
// qualified analysis into a harder operational failure. A non-empty but
// incomplete response -- some roots present, a specific policy root missing
// -- is a genuine mismatch and is not soft-skipped: it reaches
// ProjectScopeFromModel, whose error is returned as a real Go error
// (surfacing as CLI exit 1).
func revisionProjectScope(model projectmodel.Model, roots []string, policy codesignal.LayerPolicy, revision string) (projectmodel.ProjectScope, bool, error) {
	if len(model.RootScopes) == 0 {
		return projectmodel.ProjectScope{}, false, nil
	}
	resolved, err := projectmodel.ProjectScopeFromModel(model, projectScopePolicyFromConfig(roots, policy))
	if err != nil {
		return projectmodel.ProjectScope{}, false, fmt.Errorf("coach: deriving TypeScript project scope at revision %q: %w", revision, err)
	}
	return resolved, true, nil
}

// tsBypassCoverageForFold strips BuildTypeScriptLayerBypassFromModel's own
// reachability-gap term back out of bypassCoverage.Complete (recomputing it
// from modelCoverage plus only the bypass-specific budget, ambiguous-layer and
// unmatched-layer diagnostic codes) and drops the model diagnostics
// BuildTypeScriptLayerBypassFromModel re-copies onto its own Coverage, so a
// model diagnostic is never listed twice once combineProjectCoverage folds
// the result in.
func tsBypassCoverageForFold(modelCoverage, bypassCoverage projectmodel.Coverage) projectmodel.Coverage {
	adjusted := bypassCoverage
	adjusted.Complete = modelCoverage.Complete && !bypassSearchWasCutShort(bypassCoverage.Diagnostics)
	adjusted.Diagnostics = diagnosticsExcluding(bypassCoverage.Diagnostics, modelCoverage.Diagnostics)
	return adjusted
}

func bypassSearchWasCutShort(diagnostics []projectmodel.Diagnostic) bool {
	return containsProjectDiagnosticCode(diagnostics, projectmodel.DiagLayerBypassBudgetExceeded) ||
		containsProjectDiagnosticCode(diagnostics, projectmodel.DiagLayerBypassAmbiguousLayer) ||
		containsProjectDiagnosticCode(diagnostics, projectmodel.DiagLayerBypassRequiredLayerUnmatched)
}

func layerMembershipOfScope(scope *projectmodel.ProjectScope) *projectmodel.LayerMembership {
	if scope == nil {
		return nil
	}
	return scope.LayerMembership
}
