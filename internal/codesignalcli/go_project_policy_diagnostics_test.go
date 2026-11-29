package codesignalcli

import (
	"slices"
	"testing"

	"github.com/lousy-agents/coach/pkg/projectmodel"
)

func TestCombineProjectCoverageClauses(t *testing.T) {
	absorbed := projectmodel.Diagnostic{Code: "project_root_incomplete", Message: "m", Path: "p"}
	otherPath := projectmodel.Diagnostic{Code: "project_root_incomplete", Message: "m", Path: "q"}
	otherMessage := projectmodel.Diagnostic{Code: "project_root_incomplete", Message: "n", Path: "p"}

	rows := []struct {
		name   string
		model  []projectmodel.Diagnostic
		bypass []projectmodel.Diagnostic
		want   []projectmodel.Diagnostic
	}{
		{
			name:   "an identical bypass entry is absorbed by the model's",
			model:  []projectmodel.Diagnostic{absorbed},
			bypass: []projectmodel.Diagnostic{absorbed},
			want:   []projectmodel.Diagnostic{absorbed},
		},
		{
			name:   "one model entry absorbs at most one identical bypass entry",
			model:  []projectmodel.Diagnostic{absorbed},
			bypass: []projectmodel.Diagnostic{absorbed, absorbed},
			want:   []projectmodel.Diagnostic{absorbed, absorbed},
		},
		{
			name:   "identical bypass entries for distinct call sites are all kept when the model holds none",
			bypass: []projectmodel.Diagnostic{absorbed, absorbed},
			want:   []projectmodel.Diagnostic{absorbed, absorbed},
		},
		{
			name:   "the model's own repeats are kept",
			model:  []projectmodel.Diagnostic{absorbed, absorbed},
			bypass: []projectmodel.Diagnostic{absorbed},
			want:   []projectmodel.Diagnostic{absorbed, absorbed},
		},
		{
			name:   "a bypass entry with the same code and message at another path is its own entry",
			model:  []projectmodel.Diagnostic{absorbed},
			bypass: []projectmodel.Diagnostic{otherPath},
			want:   []projectmodel.Diagnostic{absorbed, otherPath},
		},
		{
			name:   "a bypass entry with the same code and path and another message is its own entry",
			model:  []projectmodel.Diagnostic{absorbed},
			bypass: []projectmodel.Diagnostic{otherMessage},
			want:   []projectmodel.Diagnostic{absorbed, otherMessage},
		},
		{
			name:   "a single bypass entry the model does not hold is kept",
			bypass: []projectmodel.Diagnostic{absorbed},
			want:   []projectmodel.Diagnostic{absorbed},
		},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			checkCombineProjectCoverageRow(t, row.model, row.bypass, row.want)
		})
	}
}

func checkCombineProjectCoverageRow(t *testing.T, model, bypass, want []projectmodel.Diagnostic) {
	t.Helper()
	got := combineProjectCoverage(
		projectmodel.Coverage{Diagnostics: model},
		projectmodel.Coverage{Diagnostics: bypass},
	).Diagnostics
	if !slices.Equal(got, want) {
		t.Fatalf("combineProjectCoverage(model=%v, bypass=%v).Diagnostics = %v, want %v", model, bypass, got, want)
	}
}

func TestCombineProjectCoverageDoesNotWriteIntoTheModelsBackingArray(t *testing.T) {
	absorbed := projectmodel.Diagnostic{Code: "project_root_incomplete", Message: "m", Path: "p"}
	extra := projectmodel.Diagnostic{Code: "project_root_incomplete", Message: "n", Path: "p"}

	model := make([]projectmodel.Diagnostic, 1, 4)
	model[0] = absorbed
	combined := combineProjectCoverage(
		projectmodel.Coverage{Diagnostics: model},
		projectmodel.Coverage{Diagnostics: []projectmodel.Diagnostic{extra}},
	)

	if want := []projectmodel.Diagnostic{absorbed, extra}; !slices.Equal(combined.Diagnostics, want) {
		t.Fatalf("combined.Diagnostics = %v, want %v", combined.Diagnostics, want)
	}
	var zero projectmodel.Diagnostic
	if spare := model[:2][1]; spare != zero {
		t.Fatalf("the model's spare capacity was written to: %v", spare)
	}

	later := projectmodel.Diagnostic{Code: "project_root_incomplete", Message: "n", Path: "q"}
	absorbing := []projectmodel.Diagnostic{absorbed, later}
	absorbingBefore := slices.Clone(absorbing)
	bypass := []projectmodel.Diagnostic{absorbed}
	bypassBefore := slices.Clone(bypass)
	combined = combineProjectCoverage(
		projectmodel.Coverage{Diagnostics: absorbing},
		projectmodel.Coverage{Diagnostics: bypass},
	)

	if want := []projectmodel.Diagnostic{absorbed, later}; !slices.Equal(combined.Diagnostics, want) {
		t.Fatalf("absorbing: combined.Diagnostics = %v, want %v", combined.Diagnostics, want)
	}
	if !slices.Equal(absorbing, absorbingBefore) {
		t.Fatalf("the model's entries were rewritten: %v, want %v", absorbing, absorbingBefore)
	}
	if !slices.Equal(bypass, bypassBefore) {
		t.Fatalf("the bypass entries were rewritten: %v, want %v", bypass, bypassBefore)
	}
}
