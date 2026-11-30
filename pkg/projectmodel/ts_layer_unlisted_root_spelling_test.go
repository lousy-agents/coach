package projectmodel

import "testing"

// A policy root and a scope's root are the same root however each is spelled, so a layer is still named when either is
// written with a leading ./ or a trailing slash. (#1043: the path.Clean of each side was pinned by no row)
func TestALayerIsNamedWhateverWayTheRootIsSpelled(t *testing.T) {
	spellings := []struct{ name, policyRoot, scopeRoot string }{
		{"policy root with a leading ./", "./src", "src"},
		{"policy root with a trailing slash", "src/", "src"},
		{"scope root with a leading ./", "src", "./src"},
		{"scope root with a trailing slash", "src", "src/"},
	}
	for _, spelling := range spellings {
		t.Run(spelling.name, func(t *testing.T) { assertStoreLayerNamed(t, spelling.policyRoot, spelling.scopeRoot) })
	}
}

func assertStoreLayerNamed(t *testing.T, policyRoot, scopeRoot string) {
	t.Helper()
	model := Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{
		{Root: scopeRoot, UnlistedPaths: []string{"src/store/s.ts"}},
	}}
	policy := ProjectScopePolicy{Roots: []string{policyRoot}, Layers: []ProjectScopePolicyLayer{{Name: "store", Prefixes: []string{"src/store"}}}}

	diagnostics := LayerSourceGapDiagnostics(model, policy, nil)

	if _, ok := layerDiagnosticFor(diagnostics, "store"); !ok {
		t.Errorf("diagnostics = %+v; want the store layer named, whatever way the root is spelled", diagnostics)
	}
}
