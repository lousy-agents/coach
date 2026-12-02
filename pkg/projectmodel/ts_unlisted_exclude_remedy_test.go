package projectmodel

import (
	"strings"
	"testing"
)

// A file that a tsconfig `exclude` leaves out on purpose is named with the exclude, so the reader sees which config
// leaves it out (#1043, #1150).
func TestTheRemedyForARootWithAProjectNamesTheExcludeToo(t *testing.T) {
	texts := map[string][]byte{"src/tsconfig.json": []byte(`{"include":["."],"exclude":["legacy"]}`)}
	one := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", ListedFiles: 1, UnlistedPaths: []string{"src/legacy/e.ts"}}}, nil, texts)
	many := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", ListedFiles: 1, UnlistedPaths: []string{"src/legacy/e.ts", "src/legacy/f.ts"}}}, nil, texts)

	if !strings.Contains(one[0].Message, "The config that covers it is src/tsconfig.json, and its exclude leaves it out. To analyse it there instead, take it out of its exclude.") {
		t.Errorf("one file: %q; want the named config and its exclude", one[0].Message)
	}
	if !strings.Contains(many[0].Message, "The config that covers them is src/tsconfig.json, and its exclude leaves them out. To analyse them there instead, take them out of its exclude.") {
		t.Errorf("two files: %q; want the pronoun to agree with the count", many[0].Message)
	}
}

func TestTheLayerRemedyNamesNoConfigEvenWhenAnExcludeLeavesTheFilesOut(t *testing.T) {
	model := Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{
		{Root: "src", UnlistedPaths: []string{"src/store/s.ts"}},
	}}
	policy := ProjectScopePolicy{Roots: []string{"src"}, Layers: []ProjectScopePolicyLayer{{Name: "store", Prefixes: []string{"src/store"}}}}

	diagnostics := LayerSourceGapDiagnostics(model, policy, nil)

	store, ok := layerDiagnosticFor(diagnostics, "store")
	if !ok || !strings.Contains(store.Message, separateTSConfigPhrase) || strings.Contains(store.Message, "src/store/tsconfig.json") {
		t.Errorf("diagnostics = %+v; want the store layer to name a separate tsconfig.json and no config path", diagnostics)
	}
}

func TestTheRemedyForALayerWithSeveralUnlistedFilesAgreesInNumber(t *testing.T) {
	model := Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{
		{Root: "src", UnlistedPaths: []string{"src/store/s.ts", "src/store/t.ts"}},
	}}
	policy := ProjectScopePolicy{Roots: []string{"src"}, Layers: []ProjectScopePolicyLayer{{Name: "store", Prefixes: []string{"src/store"}}}}

	diagnostics := LayerSourceGapDiagnostics(model, policy, nil)

	store, ok := layerDiagnosticFor(diagnostics, "store")
	if !ok || !strings.Contains(store.Message, "so the layer rules did not read them (src/store/s.ts, src/store/t.ts). To analyse them, "+separateTSConfigPhrase) {
		t.Errorf("diagnostics = %+v; want the store layer's remedy to agree in the plural", diagnostics)
	}
}
