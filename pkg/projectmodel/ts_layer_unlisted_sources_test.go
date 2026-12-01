package projectmodel

import (
	"strings"
	"testing"
)

func layerDiagnosticFor(diagnostics []Diagnostic, layer string) (Diagnostic, bool) {
	for _, d := range diagnostics {
		if d.Code == DiagLayerSourcesUnlisted && strings.HasPrefix(d.Message, "layer "+`"`+layer+`"`) {
			return d, true
		}
	}
	return Diagnostic{}, false
}

// A layer is named with the count of its unlisted sources, counted once however many roots hold the file and however
// many of the layer's prefixes contain it.
func TestALayerThatContainsUnlistedSourcesIsNamedWithTheirCount(t *testing.T) {
	model := Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{
		{Root: ".", CandidateFiles: 1, AnalyzedFiles: 1, UnlistedPaths: []string{"src/extra/e.ts", "src/store/s.ts", "src/store/t.ts"}},
		{Root: "src", UnlistedPaths: []string{"src/extra/e.ts", "src/store/s.ts", "src/store/t.ts"}},
		{Root: "other", UnlistedPaths: []string{"other/store/o.ts"}},
	}}
	policy := ProjectScopePolicy{
		Roots: []string{".", "src"},
		Layers: []ProjectScopePolicyLayer{
			{Name: "store", Prefixes: []string{"src/store", "src/store/s.ts"}},
			{Name: "handlers", Prefixes: []string{"src/handlers"}},
			{Name: "alien", Prefixes: []string{"other/store"}},
		},
	}

	diagnostics := LayerSourceGapDiagnostics(model, policy, nil)

	store, ok := layerDiagnosticFor(diagnostics, "store")
	if !ok || !hasToken(store.Message, "store") || !hasToken(store.Message, "2") {
		t.Errorf("diagnostics = %+v; want the store layer named with 2 unlisted sources, once", diagnostics)
	}
	for _, layer := range []string{"handlers", "alien"} {
		if _, ok := layerDiagnosticFor(diagnostics, layer); ok {
			t.Errorf("diagnostics = %+v; the %s layer has none in the policy's roots, and a root outside the policy is not read", diagnostics, layer)
		}
	}
}
