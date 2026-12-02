package projectmodel

import (
	"context"
	"io/fs"
	"sort"
)

// Deprecated: call BuildTypeScriptModelViaSidecar once and pass the Model to
// BuildTypeScriptLayerBypassFromModel / BuildTypeScriptReachabilityFromModel
// instead, so multiple derivations share one sidecar round trip.
func BuildTypeScriptLayerBypass(ctx context.Context, snapshot fs.FS, meta SnapshotMeta, opts TSSidecarOptions, requiredLayer BypassLayer) (LayerBypassResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	model, err := BuildTypeScriptModelViaSidecar(ctx, snapshot, meta, opts)
	if err != nil {
		return LayerBypassResult{}, err
	}

	return BuildTypeScriptLayerBypassFromModel(ctx, model, requiredLayer), nil
}

// BuildTypeScriptLayerBypassFromModel's per-pair witness evaluation is never
// gated on model.Coverage.Complete or any reachability-gap diagnostic: an
// unrelated source's own routine gap (e.g. a handler delegating one hop into
// a helper/service function) must never suppress a different,
// already-fully-resolved witness. LayerBypassResult.Coverage.Complete is
// instead computed independently below, so incompleteness is still reported
// honestly at the result level even though it never suppresses a witness.
//
// That result-level Coverage.Complete still folds together three causes with
// their own diagnostic codes: a required layer that matches no file
// (DiagLayerBypassRequiredLayerUnmatched), a node on a followed path with no
// source position (DiagLayerBypassAmbiguousLayer; see
// tsLayerBypassDiagnostics) and a budget or deadline
// (DiagLayerBypassBudgetExceeded). A caller that treats this
// LayerBypassResult as the customer-facing verdict must re-derive
// completeness per findable witness the way
// internal/codesignalcli/ts_project_revision.go's tsBypassCoverageForFold
// does, rather than trusting this field directly.
func BuildTypeScriptLayerBypassFromModel(budgetCtx context.Context, model Model, requiredLayer BypassLayer) LayerBypassResult {
	if budgetCtx == nil {
		budgetCtx = context.Background()
	}

	sources := tsReachabilitySourcesReachedASink(model.ReachabilityFacts)
	sinks := tsLayerBypassSinks(model.ReachabilityFacts)
	adjacency := buildCallGraphAdjacency(model.CallFacts)
	nodePositions := tsLayerBypassNodePositions(model.CallFacts)

	requiredLayerNodes, layerUnmatched := tsLayerBypassRequiredLayerNodes(model.Files, nodePositions, requiredLayer)

	bypassAdjacency := adjacency
	if !layerUnmatched {
		bypassAdjacency = removeLayerNodesFromAdjacency(adjacency, requiredLayerNodes)
	}

	search := tsLayerBypassRunSearch(budgetCtx, sources, sinks, bypassAdjacency, nodePositions, requiredLayer, layerUnmatched)

	diagnostics := tsLayerBypassDiagnostics(model.Coverage.Diagnostics, requiredLayer, layerUnmatched, search.unclassifiedNodeSeen, search.truncatedSearch)

	complete := model.Coverage.Complete && !tsReachabilityHasGap(model.Coverage.Diagnostics) && !TypeScriptFrameworkTypesUnavailable(model.Coverage.Diagnostics) && !TypeScriptNoRouteSources(model.Coverage.Diagnostics) && !layerUnmatched && !search.truncatedSearch

	sort.Slice(search.witnesses, func(i, j int) bool {
		if search.witnesses[i].Source != search.witnesses[j].Source {
			return search.witnesses[i].Source < search.witnesses[j].Source
		}
		return search.witnesses[i].Sink < search.witnesses[j].Sink
	})

	return LayerBypassResult{
		Witnesses: search.witnesses,
		Sources:   sources,
		Algorithm: TSLayerBypassAlgorithm,
		Coverage: canonicalCoverage(Coverage{
			Phase:    "ts_layer_bypass",
			Complete: complete,
			Counts: map[string]int{
				"sources_identified":           len(sources),
				"sinks_identified":             len(sinks),
				"source_sink_pairs_total":      len(sources) * len(sinks),
				"source_sink_pairs_evaluated":  search.evaluated,
				"source_sink_pairs_truncated":  search.truncatedPairs,
				"witnesses_found":              len(search.witnesses),
				"required_layer_nodes_matched": len(requiredLayerNodes),
				"search_nodes_visited":         search.nodesVisited,
			},
			Diagnostics: diagnostics,
		}),
	}
}

func tsLayerBypassSinks(facts []ReachabilityFact) []string {
	seen := map[string]bool{}
	for _, f := range facts {
		seen[f.Sink] = true
	}
	return mapKeysSorted(seen)
}

// tsLayerBypassBudgetMessage is the advice for a TypeScript search cut short by its budget or deadline. The code is
// shared with the Go searches, whose advice names the Go build cache, and a TypeScript scan does not compile Go packages.
const tsLayerBypassBudgetMessage = "the layer-bypass search did not run to completion, because its budget or deadline was reached, so the absence of a witness does not mean there is no bypass; narrow the policy's roots, or re-run when the machine is less loaded"

// tsLayerBypassDiagnostics adds the diagnostic for each cause that happened and
// no other. A layer that matches no file is unmatched and never also ambiguous,
// since no search ran to be ambiguous about; a matched layer is ambiguous only
// when a node on a followed path has no source position; the budget diagnostic
// follows a budget or deadline alone.
func tsLayerBypassDiagnostics(base []Diagnostic, requiredLayer BypassLayer, layerUnmatched, unclassifiedNodeSeen, truncatedSearch bool) []Diagnostic {
	diagnostics := append([]Diagnostic{}, base...)
	switch {
	case layerUnmatched:
		diagnostics = append(diagnostics, requiredLayerUnmatchedDiagnostic(requiredLayer, tsRequiredLayerUnmatched))
	case unclassifiedNodeSeen && !containsDiagnosticCode(diagnostics, DiagLayerBypassAmbiguousLayer):
		diagnostics = append(diagnostics, Diagnostic{Code: DiagLayerBypassAmbiguousLayer})
	}
	if truncatedSearch && !containsDiagnosticCode(diagnostics, DiagLayerBypassBudgetExceeded) {
		diagnostics = append(diagnostics, Diagnostic{Code: DiagLayerBypassBudgetExceeded, Message: tsLayerBypassBudgetMessage})
	}
	return diagnostics
}
