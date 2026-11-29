package projectmodel

import (
	"regexp"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

func hasToken(message, token string) bool {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(token) + `\b`).MatchString(message)
}

// A root whose TypeScript no tsconfig lists is named with the count of its unlisted files. It makes the model
// incomplete only when no project lists any file of the root: with one that lists some, the rest is a gap the report
// names and `complete` keeps its value, which is the owner's to rule on (#1031). Each clause below flips alone.
func TestARootWithUnlistedSourcesIsNamedAndIsIncompleteOnlyWhenNoProjectListsAFileOfIt(t *testing.T) {
	cases := []struct {
		name       string
		scope      RootScope
		diagnosed  bool
		incomplete bool
	}{
		{"unlisted sources and no listed file", RootScope{Root: "b", UnlistedPaths: []string{"b/y.ts"}}, true, true},
		{"unlisted sources beside a listed file", RootScope{Root: ".", CandidateFiles: 1, AnalyzedFiles: 1, UnlistedPaths: []string{"top.ts"}}, true, false},
		{"no unlisted source and no listed file", RootScope{Root: "docs"}, false, false},
		{"no unlisted source", RootScope{Root: "a", CandidateFiles: 1, AnalyzedFiles: 1}, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			diagnostics, incomplete := rootSourcesUnlistedDiagnostics([]RootScope{c.scope})

			if (len(diagnostics) == 1) != c.diagnosed || incomplete != c.incomplete {
				t.Fatalf("rootSourcesUnlistedDiagnostics = %+v, %v; want diagnosed %v, incomplete %v", diagnostics, incomplete, c.diagnosed, c.incomplete)
			}
		})
	}
}

func TestTheRootDiagnosticNamesTheRootTheCountAndTheLimit(t *testing.T) {
	scope := RootScope{Root: "b", UnlistedPaths: []string{"b/y.ts", "b/z.tsx", "b/w.ts"}}

	diagnostics, _ := rootSourcesUnlistedDiagnostics([]RootScope{scope})

	if len(diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v; want one", diagnostics)
	}
	got := diagnostics[0]
	if got.Code != DiagRootSourcesUnlisted || got.Path != "b" {
		t.Errorf("code %q path %q; want %q for root b", got.Code, got.Path, DiagRootSourcesUnlisted)
	}
	for _, want := range []string{`"b"`, "3", "tsconfig.json", "#628"} {
		if !strings.Contains(got.Message, want) {
			t.Errorf("message %q does not contain %q", got.Message, want)
		}
	}
}

func TestAnUnlistedRootFlipsTheModelToIncompleteAndNamesItInTheCoverage(t *testing.T) {
	response := projectbridge.Response{
		Coverage:   projectbridge.Coverage{Complete: true},
		RootScopes: []projectbridge.RootScopeFact{{Root: "b", UnlistedPaths: []string{"b/y.ts"}}},
	}

	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{}, response, nil)

	if model.Coverage.Complete {
		t.Errorf("coverage = %+v; want incomplete", model.Coverage)
	}
	if len(model.Coverage.Diagnostics) != 1 || model.Coverage.Diagnostics[0].Code != DiagRootSourcesUnlisted {
		t.Errorf("diagnostics = %+v; want one %s", model.Coverage.Diagnostics, DiagRootSourcesUnlisted)
	}
}

func TestAnUnlistedSourceBesideAListedOneLeavesTheModelCompleteAndNamesItInTheCoverage(t *testing.T) {
	response := projectbridge.Response{
		Coverage:   projectbridge.Coverage{Complete: true},
		RootScopes: []projectbridge.RootScopeFact{{Root: ".", CandidateFiles: 1, AnalyzedFiles: 1, AnalyzedPaths: []string{"pkg/p.ts"}, UnlistedPaths: []string{"top.ts"}}},
	}

	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{}, response, nil)

	if !model.Coverage.Complete {
		t.Errorf("coverage = %+v; want complete as before", model.Coverage)
	}
	if len(model.Coverage.Diagnostics) != 1 || model.Coverage.Diagnostics[0].Code != DiagRootSourcesUnlisted {
		t.Errorf("diagnostics = %+v; want one %s", model.Coverage.Diagnostics, DiagRootSourcesUnlisted)
	}
}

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
	model := Model{RootScopes: []RootScope{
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

	diagnostics := LayerSourceGapDiagnostics(model, policy)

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
