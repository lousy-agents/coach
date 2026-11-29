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
type unlistedRootCase struct {
	name       string
	scope      RootScope
	diagnosed  bool
	incomplete bool
}

func (c unlistedRootCase) check(t *testing.T) {
	diagnostics, incomplete := rootSourcesUnlistedDiagnostics([]RootScope{c.scope})

	if (len(diagnostics) == 1) != c.diagnosed || incomplete != c.incomplete {
		t.Fatalf("rootSourcesUnlistedDiagnostics = %+v, %v; want diagnosed %v, incomplete %v", diagnostics, incomplete, c.diagnosed, c.incomplete)
	}
}

func TestARootWithUnlistedSourcesIsNamedAndIsIncompleteOnlyWhenNoProjectListsAFileOfIt(t *testing.T) {
	cases := []unlistedRootCase{
		{"unlisted sources and no listed file", RootScope{Root: "b", UnlistedPaths: []string{"b/y.ts"}}, true, true},
		{"unlisted sources beside a listed file", RootScope{Root: ".", CandidateFiles: 1, AnalyzedFiles: 1, UnlistedPaths: []string{"top.ts"}}, true, false},
		{"unlisted sources beside files that a project elsewhere lists", RootScope{Root: "src", ListedFiles: 1, UnlistedPaths: []string{"src/extra/e.ts"}}, true, false},
		{"no unlisted source and no listed file", RootScope{Root: "docs"}, false, false},
		{"no unlisted source", RootScope{Root: "a", CandidateFiles: 1, AnalyzedFiles: 1}, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, c.check)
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
		Coverage:   projectbridge.Coverage{Complete: true, Counts: map[string]int{"tsconfig_count": 1}},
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
		Coverage:   projectbridge.Coverage{Complete: true, Counts: map[string]int{"tsconfig_count": 1}},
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

// With no tsconfig opened at all every source is unlisted, and the sidecar has already said why with `ts_no_project_config`;
// naming each root and layer as well would bury that cause, which is the one the reader needs first (#1019).
func TestWhenNoTsconfigWasOpenedTheRootsAreNotNamedAgain(t *testing.T) {
	response := projectbridge.Response{
		Coverage: projectbridge.Coverage{
			Complete:    false,
			Counts:      map[string]int{"tsconfig_count": 0},
			Diagnostics: []projectbridge.Diagnostic{{Code: "ts_no_project_config", Message: "no tsconfig.json was discovered while .ts/.tsx sources were provided"}},
		},
		RootScopes: []projectbridge.RootScopeFact{{Root: "src", UnlistedPaths: []string{"src/a.ts"}}},
	}

	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{}, response, nil)

	if len(model.Coverage.Diagnostics) != 1 || model.Coverage.Diagnostics[0].Code != "ts_no_project_config" {
		t.Errorf("diagnostics = %+v; want only ts_no_project_config", model.Coverage.Diagnostics)
	}
}

func TestWhenNoTsconfigWasOpenedNoLayerIsNamed(t *testing.T) {
	model := Model{
		Coverage:   Coverage{Counts: map[string]int{"tsconfig_count": 0}},
		RootScopes: []RootScope{{Root: "src", UnlistedPaths: []string{"src/store/s.ts"}}},
	}
	policy := ProjectScopePolicy{Roots: []string{"src"}, Layers: []ProjectScopePolicyLayer{{Name: "store", Prefixes: []string{"src/store"}}}}

	if diagnostics := LayerSourceGapDiagnostics(model, policy); len(diagnostics) != 0 {
		t.Errorf("diagnostics = %+v; want none", diagnostics)
	}
}
