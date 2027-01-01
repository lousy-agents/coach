package projectmodel

import (
	"context"
	"io/fs"

	"github.com/lousy-agents/coach/pkg/domain"
)

// Deprecated: call BuildTypeScriptModelViaSidecar once and pass the Model to
// BuildTypeScriptReachabilityFromModel / BuildTypeScriptLayerBypassFromModel
// instead, so multiple derivations share one sidecar round trip.
func BuildTypeScriptReachability(ctx context.Context, snapshot fs.FS, meta SnapshotMeta, opts TSSidecarOptions) (ReachabilityResult, error) {
	model, err := BuildTypeScriptModelViaSidecar(ctx, snapshot, meta, opts)
	if err != nil {
		return ReachabilityResult{}, err
	}
	return BuildTypeScriptReachabilityFromModel(model), nil
}

func BuildTypeScriptReachabilityFromModel(model Model) ReachabilityResult {
	return ReachabilityResult{
		Facts:     model.ReachabilityFacts,
		Sources:   tsReachabilitySourcesReachedASink(model.ReachabilityFacts),
		Algorithm: TSReachabilityAlgorithm,
		Coverage:  tsReachabilityCoverage(model.Coverage),
	}
}

// tsReachabilitySourcesReachedASink is narrower than BuildGoReachability's
// Sources, which lists every registry source function found in the
// snapshot even when it reached no sink: the sidecar only emits a
// ReachabilityFactWire for a call that actually resolved to a sink, so a
// source with no resolved sink never appears here.
func tsReachabilitySourcesReachedASink(facts []ReachabilityFact) []string {
	seen := map[string]bool{}
	for _, f := range facts {
		seen[f.Source] = true
	}
	return mapKeysSorted(seen)
}

// tsReachabilityGapDiagnosticCodes lists every diagnostic code
// js/semantics/src/project-sidecar/reachability.ts's recordGapDiagnostic
// call sites can emit (see that file's gapDiagnosticInfo and
// handleCallInSource) -- kept in lockstep with those literal strings, the
// same way TSReachabilityAlgorithm mirrors REACHABILITY_ALGORITHM. Each one
// means "this hop was deliberately left unverified by the depth-1 walk,"
// never an import/config/budget failure, so Model.Coverage.Complete (what
// internal/codesignalcli/ts_project_backend.go publishes as CLI
// ProjectCoverage) does not flip on their presence -- see analyze.ts's
// runProjects. Reachability's own completeness is derived from them here
// instead.
var tsReachabilityGapDiagnosticCodes = map[string]bool{
	"ts_reachability_dynamic_import_gap":          true,
	"ts_reachability_unresolved_handler_gap":      true,
	"ts_reachability_standard_library_gap":        true,
	"ts_reachability_local_call_not_followed_gap": true,
	"ts_reachability_type_only_gap":               true,
	"ts_reachability_unresolved_type_gap":         true,
	domain.TSGapUntracedRouteReceiver:             true,
	domain.TSGapSpecifierHopCap:                   true,
	domain.TSGapUnreadRoutePath:                   true,
	domain.TSGapUnmatchedSinkCall:                 true,
	"ts_reachability_unestablished_import_gap":    true,
}

// TypeScriptReachabilityHasGap is whether diagnostics hold a hop the depth-1 reachability walk deliberately left
// unverified, which bounds what the layer-bypass search could see.
func TypeScriptReachabilityHasGap(diagnostics []Diagnostic) bool {
	return tsReachabilityHasGap(diagnostics)
}

// TypeScriptUnsearchedHandlerCount is how many route handlers the depth-1 walk never entered: handlers registered as an inline
// function, bound through something other than a named function declaration, or resolved through a dynamic import. One
// diagnostic is raised per registration site, so the count is the number of such handlers.
func TypeScriptUnsearchedHandlerCount(diagnostics []Diagnostic) int {
	return domain.CountDiagnostics(diagnostics, domain.IsUnenteredHandlerGap)
}

// TypeScriptUntracedRouteCallCount is how many route-shaped calls, on a receiver neither its types nor its import trace, the
// search could not enter. One diagnostic is raised per source line, so the count is a floor.
func TypeScriptUntracedRouteCallCount(diagnostics []Diagnostic) int {
	return domain.CountDiagnostics(diagnostics, domain.IsUntracedRouteGap)
}

// TypeScriptUnreadRoutePathCount is how many typed route registrations the search did not enter because their path was a
// string it could not read, a floor for the same reason.
func TypeScriptUnreadRoutePathCount(diagnostics []Diagnostic) int {
	return domain.CountDiagnostics(diagnostics, domain.IsUnreadRoutePathGap)
}

// TypeScriptUnmatchedSinkCallCount is how many resolved calls named a registry sink method on a value of the sink class's
// type without the registry matching their declaration, a floor for the same reason.
func TypeScriptUnmatchedSinkCallCount(diagnostics []Diagnostic) int {
	return domain.CountDiagnostics(diagnostics, domain.IsUnmatchedSinkCallGap)
}

// TypeScriptDynamicImportCallGapCount is how many calls, inside handlers the walk did enter, go through a dynamic import and
// were not followed.
func TypeScriptDynamicImportCallGapCount(diagnostics []Diagnostic) int {
	return domain.CountDiagnostics(diagnostics, domain.IsDynamicImportCallGap)
}

// TypeScriptUnestablishedImportCount is how many static imports, in the code searched for a route handler, name no file in the
// snapshot and no module the project establishes outside it. The search never read what each loads.
func TypeScriptUnestablishedImportCount(diagnostics []Diagnostic) int {
	return domain.CountDiagnostics(diagnostics, domain.IsUnestablishedImportGap)
}

// TypeScriptReachabilityHasLocalCallGap is whether the depth-1 walk left at least one call to a function declared in the
// snapshot unfollowed, whatever else it left unverified. That alone makes "the search followed only the handler's own body"
// true of the scan.
func TypeScriptReachabilityHasLocalCallGap(diagnostics []Diagnostic) bool {
	for _, d := range diagnostics {
		if d.Code == "ts_reachability_local_call_not_followed_gap" {
			return true
		}
	}
	return false
}

// TypeScriptReachabilityLocalCallGapsOnly is whether the only hops the depth-1 walk left unverified are calls to functions
// declared in the snapshot: at least one such call, and no handler left unsearched, no dynamic import, and no unresolved type
// beside it. Only then is the bound by design the whole story, and the incomplete-coverage warning would add nothing.
func TypeScriptReachabilityLocalCallGapsOnly(diagnostics []Diagnostic) bool {
	for _, d := range diagnostics {
		if d.Code != "ts_reachability_local_call_not_followed_gap" && tsReachabilityGapDiagnosticCodes[d.Code] {
			return false
		}
	}
	return TypeScriptReachabilityHasLocalCallGap(diagnostics)
}

func tsReachabilityHasGap(diagnostics []Diagnostic) bool {
	for _, d := range diagnostics {
		if tsReachabilityGapDiagnosticCodes[d.Code] {
			return true
		}
	}
	return false
}

func tsReachabilityCoverage(modelCoverage Coverage) Coverage {
	coverage := modelCoverage
	coverage.Complete = coverage.Complete && !tsReachabilityHasGap(coverage.Diagnostics)
	return coverage
}
