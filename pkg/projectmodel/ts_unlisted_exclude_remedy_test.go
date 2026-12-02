package projectmodel

import (
	"strings"
	"testing"
)

// A file that a tsconfig `exclude` leaves out on purpose is reported the same as one its include misses, because the
// scan cannot tell the two apart, so the remedy names both ways to reach it. (#1043)
func TestTheRemedyForARootWithAProjectNamesTheExcludeToo(t *testing.T) {
	one := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", ListedFiles: 1, UnlistedPaths: []string{"src/legacy/e.ts"}}}, nil, map[string][]byte{"src/tsconfig.json": []byte(`{"include":["."],"exclude":["legacy"]}`)})
	many := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", ListedFiles: 1, UnlistedPaths: []string{"src/legacy/e.ts", "src/legacy/f.ts"}}}, nil, map[string][]byte{"src/tsconfig.json": []byte(`{"include":["."],"exclude":["legacy"]}`)})

	if !strings.Contains(one[0].Message, "an edit to its include or exclude can change or break the build") {
		t.Errorf("one file: %q; want it added to the include or taken out of its exclude", one[0].Message)
	}
	if !strings.Contains(many[0].Message, "an edit to its include or exclude can change or break the build") {
		t.Errorf("two files: %q; want the pronoun to agree with the count", many[0].Message)
	}
}

func TestTheRemedyForARootNoProjectListsIsNotAboutAnExclude(t *testing.T) {
	uncovered := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "b", UnlistedPaths: []string{"b/y.ts"}}}, nil, nil)

	if strings.Contains(uncovered[0].Message, "exclude") {
		t.Errorf("uncovered root: %q; a root that no project lists is not one whose exclude can be the cause", uncovered[0].Message)
	}
}

func TestTheRemedyForALayerNamesTheExcludeToo(t *testing.T) {
	model := Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{
		{Root: "src", UnlistedPaths: []string{"src/store/s.ts"}},
	}}
	policy := ProjectScopePolicy{Roots: []string{"src"}, Layers: []ProjectScopePolicyLayer{{Name: "store", Prefixes: []string{"src/store"}}}}

	diagnostics := LayerSourceGapDiagnostics(model, policy, nil)

	store, ok := layerDiagnosticFor(diagnostics, "store")
	if !ok || !strings.Contains(store.Message, "an edit to the build's include or exclude can change or break the build") {
		t.Errorf("diagnostics = %+v; want the store layer's remedy to name the exclude", diagnostics)
	}
}

func TestTheRemedyForALayerWithSeveralUnlistedFilesAgreesInNumber(t *testing.T) {
	model := Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{
		{Root: "src", UnlistedPaths: []string{"src/store/s.ts", "src/store/t.ts"}},
	}}
	policy := ProjectScopePolicy{Roots: []string{"src"}, Layers: []ProjectScopePolicyLayer{{Name: "store", Prefixes: []string{"src/store"}}}}

	diagnostics := LayerSourceGapDiagnostics(model, policy, nil)

	store, ok := layerDiagnosticFor(diagnostics, "store")
	if !ok || !strings.Contains(store.Message, "so the layer rules did not read them (src/store/s.ts, src/store/t.ts). To analyse them, add a tsconfig.json in a directory the build does not compile, in the directory that holds them, whose include lists them. Coach reads tsconfig.json from the committed HEAD in a --baseline scan, so commit the new file and rerun, or scan with --worktree to read it uncommitted. Adding a file to a build config adds it to that config's type-check, and its rootDir or outDir can reject it, so an edit can change or break the build") {
		t.Errorf("diagnostics = %+v; want the store layer's remedy to name the exclude in the plural", diagnostics)
	}
}
