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

// A root whose TypeScript no tsconfig lists is named with the count of its unlisted files, whether or not a project
// lists some other file of the root. Each clause below flips alone.
type unlistedRootCase struct {
	name      string
	scope     RootScope
	diagnosed bool
}

func (c unlistedRootCase) check(t *testing.T) {
	diagnostics := rootSourcesUnlistedDiagnostics([]RootScope{c.scope}, nil, nil)

	if (len(diagnostics) == 1) != c.diagnosed {
		t.Fatalf("rootSourcesUnlistedDiagnostics = %+v; want diagnosed %v", diagnostics, c.diagnosed)
	}
}

func TestARootWithUnlistedSourcesIsNamed(t *testing.T) {
	cases := []unlistedRootCase{
		{"unlisted sources and no listed file", RootScope{Root: "b", UnlistedPaths: []string{"b/y.ts"}}, true},
		{"unlisted sources beside a listed file", RootScope{Root: ".", CandidateFiles: 1, AnalyzedFiles: 1, UnlistedPaths: []string{"top.ts"}}, true},
		{"unlisted sources beside files that a project elsewhere lists", RootScope{Root: "src", ListedFiles: 1, UnlistedPaths: []string{"src/extra/e.ts"}}, true},
		{"no unlisted source and no listed file", RootScope{Root: "docs"}, false},
		{"no unlisted source", RootScope{Root: "a", CandidateFiles: 1, AnalyzedFiles: 1}, false},
	}
	for _, c := range cases {
		t.Run(c.name, c.check)
	}
}

func TestTheRootDiagnosticNamesTheRootTheCountAndTheLimit(t *testing.T) {
	scope := RootScope{Root: "b", UnlistedPaths: []string{"b/y.ts", "b/z.tsx", "b/w.ts"}}

	diagnostics := rootSourcesUnlistedDiagnostics([]RootScope{scope}, nil, nil)

	if len(diagnostics) != 1 {
		t.Fatalf("diagnostics = %+v; want one", diagnostics)
	}
	got := diagnostics[0]
	if got.Code != DiagRootSourcesUnlisted || got.Path != "b" {
		t.Errorf("code %q path %q; want %q for root b", got.Code, got.Path, DiagRootSourcesUnlisted)
	}
	for _, want := range []string{`"b"`, "3", "tsconfig.json", "Coach reads each tsconfig.json under a root, and the configs they reference."} {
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

func TestAnUnlistedSourceBesideAListedOneFlipsTheModelToIncompleteAndNamesItInTheCoverage(t *testing.T) {
	response := projectbridge.Response{
		Coverage:   projectbridge.Coverage{Complete: true, Counts: map[string]int{"tsconfig_count": 1}},
		RootScopes: []projectbridge.RootScopeFact{{Root: ".", CandidateFiles: 1, AnalyzedFiles: 1, AnalyzedPaths: []string{"pkg/p.ts"}, UnlistedPaths: []string{"top.ts"}}},
	}

	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{}, response, nil)

	if model.Coverage.Complete {
		t.Errorf("coverage = %+v; want incomplete", model.Coverage)
	}
	if len(model.Coverage.Diagnostics) != 1 || model.Coverage.Diagnostics[0].Code != DiagRootSourcesUnlisted {
		t.Errorf("diagnostics = %+v; want one %s", model.Coverage.Diagnostics, DiagRootSourcesUnlisted)
	}
}
