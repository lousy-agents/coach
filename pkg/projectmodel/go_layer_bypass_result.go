package projectmodel

import (
	"slices"
	"sort"
	"time"
)

func assembleLayerBypassResult(loaded *loadedGoSnapshot, callGraph CallGraphResult, sources, sinks []string, requiredLayerNodes map[string]bool, search layerBypassSearch, sourceDiagnostics, dirDiagnostics []Diagnostic, sourcesComplete, dirsComplete bool, layerCause goLayerCause, opts LayerBypassOptions, start time.Time, memDelta int64) LayerBypassResult {
	diagnostics := append([]Diagnostic{}, callGraph.Coverage.Diagnostics...)
	diagnostics = append(diagnostics, sourceDiagnostics...)
	diagnostics = append(diagnostics, diagnosticsNotIn(dirDiagnostics, sourceDiagnostics)...)
	diagnostics = layerCause.diagnostics(diagnostics, opts.RequiredLayer, search.unclassifiedNodeSeen)
	if search.truncatedSearch && !containsDiagnosticCode(diagnostics, DiagLayerBypassBudgetExceeded) {
		diagnostics = append(diagnostics, Diagnostic{Code: DiagLayerBypassBudgetExceeded})
	}

	diagnostics = append(diagnostics, search.functionValues.diagnostics()...)
	diagnostics = append(diagnostics, search.passedValues.diagnostics()...)
	noSources := searchedNoSource(sources, sourcesComplete, loaded.programsBuilt(), opts.RequiredLayer)
	if noSources {
		diagnostics = append(diagnostics, Diagnostic{Code: DiagLayerBypassNoSources})
	}

	sort.Slice(search.witnesses, func(i, j int) bool {
		if search.witnesses[i].Source != search.witnesses[j].Source {
			return search.witnesses[i].Source < search.witnesses[j].Source
		}
		return search.witnesses[i].Sink < search.witnesses[j].Sink
	})

	return LayerBypassResult{
		Witnesses: search.witnesses,
		Sources:   sources,
		Algorithm: LayerBypassAlgorithm,
		Coverage: canonicalCoverage(Coverage{
			Phase:    "go_layer_bypass",
			Complete: callGraph.Coverage.Complete && sourcesComplete && dirsComplete && !search.truncatedSearch && !search.layerNotApplied && !noSources,
			Counts: map[string]int{
				"sources_identified":               len(sources),
				"sinks_pinned":                     len(sinks),
				"source_sink_pairs_total":          len(sources) * len(sinks),
				"source_sink_pairs_evaluated":      search.evaluated,
				"source_sink_pairs_truncated":      search.truncatedPairs,
				"witnesses_found":                  len(search.witnesses),
				"required_layer_nodes_matched":     len(requiredLayerNodes),
				"underlying_call_sites_seen":       callGraph.Coverage.Counts["call_sites_seen"],
				"underlying_unresolved_call_sites": unresolvedCallSiteCount(callGraph.Coverage.Counts),
				"ssa_programs_built":               loaded.programsBuilt(),
				"search_nodes_visited":             search.nodesVisited,
				"runtime_ms":                       int(time.Since(start) / time.Millisecond),
				"memory_bytes":                     int(memDelta),
			},
			Budgets:     effectiveLayerBypassBudgets(opts),
			Diagnostics: diagnostics,
		}),
	}
}

// searchedNoSource reports a search asked for by a required layer whose source walk read every root and found no
// route handler. A walk cut short has its own cause, and so does a module that built no program: with nothing loaded,
// a handler may be there, and the load failure is what the reader has to fix.
func searchedNoSource(sources []string, sourcesComplete bool, programsBuilt int, layer BypassLayer) bool {
	return len(layer.Prefixes) > 0 && sourcesComplete && programsBuilt > 0 && len(sources) == 0
}

// diagnosticsNotIn drops from diagnostics the entries seen already: the source walk and the position walk each report
// the budget they stopped at, and one budget is one diagnostic.
func diagnosticsNotIn(diagnostics, seen []Diagnostic) []Diagnostic {
	var rest []Diagnostic
	for _, diagnostic := range diagnostics {
		if !slices.Contains(seen, diagnostic) {
			rest = append(rest, diagnostic)
		}
	}
	return rest
}
