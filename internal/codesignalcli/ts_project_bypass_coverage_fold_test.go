package codesignalcli

import (
	"testing"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

type bypassFoldRow struct {
	name          string
	modelComplete bool
	bypassCodes   []string
	wantComplete  bool
}

func bypassCoverageWith(complete bool, codes []string) projectmodel.Coverage {
	coverage := projectmodel.Coverage{Complete: complete}
	for _, code := range codes {
		coverage.Diagnostics = append(coverage.Diagnostics, projectmodel.Diagnostic{Code: code})
	}
	return coverage
}

func (row bypassFoldRow) run(t *testing.T) {
	adjusted := tsBypassCoverageForFold(projectmodel.Coverage{Complete: row.modelComplete}, bypassCoverageWith(false, row.bypassCodes))
	if adjusted.Complete != row.wantComplete {
		t.Fatalf("Complete = %v, want %v", adjusted.Complete, row.wantComplete)
	}
}

func TestTSBypassCoverageForFoldIsIncompleteForEachCauseThatCutTheSearchShort(t *testing.T) {
	rows := []bypassFoldRow{
		{"no bypass diagnostic and a complete model", true, nil, true},
		{"a routine reachability gap alone", true, []string{"ts_reachability_local_call_not_followed_gap"}, true},
		{"a budget or deadline", true, []string{projectmodel.DiagLayerBypassBudgetExceeded}, false},
		{"a node on a followed path with no source position", true, []string{projectmodel.DiagLayerBypassAmbiguousLayer}, false},
		{"a required layer that matches no file", true, []string{projectmodel.DiagLayerBypassRequiredLayerUnmatched}, false},
		{"an incomplete model with no bypass diagnostic", false, nil, false},
	}
	for _, row := range rows {
		t.Run(row.name, row.run)
	}
}

func TestTSBypassCoverageForFoldDropsTheModelDiagnosticsItWasHandedBack(t *testing.T) {
	model := projectmodel.Diagnostic{Code: "ts_reachability_local_call_not_followed_gap"}
	bypass := projectmodel.Coverage{Diagnostics: []projectmodel.Diagnostic{model, {Code: projectmodel.DiagLayerBypassRequiredLayerUnmatched}}}

	adjusted := tsBypassCoverageForFold(projectmodel.Coverage{Complete: true, Diagnostics: []projectmodel.Diagnostic{model}}, bypass)

	if len(adjusted.Diagnostics) != 1 || adjusted.Diagnostics[0].Code != projectmodel.DiagLayerBypassRequiredLayerUnmatched {
		t.Fatalf("Diagnostics = %+v, want the unmatched-layer diagnostic alone", adjusted.Diagnostics)
	}
}
