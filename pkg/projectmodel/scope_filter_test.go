package projectmodel

import (
	"reflect"
	"strings"
	"testing"
)

func isTestPath(p string) bool {
	return strings.HasSuffix(p, ".test.ts") || strings.HasSuffix(p, "_test.go")
}

func scopeFilterModel() Model {
	return Model{
		Files: []File{{Path: "app/a.ts"}, {Path: "app/a.test.ts"}, {Path: "app/a.go"}, {Path: "app/a_test.go"}},
		Packages: []Package{
			{ID: "package:app", Path: "app", Files: []string{"app/a.go", "app/a_test.go"}},
		},
		ImportEdges: []ImportEdge{
			{From: "file:app/a.ts", To: "file:lib/l.ts", Site: "app/a.ts:1"},
			{From: "file:app/a.test.ts", To: "file:lib/l.ts", Site: "app/a.test.ts:1"},
			{From: "file:app/a.ts", To: "file:lib/l.test.ts", Site: "app/a.ts:2"},
			{From: "package:app", To: "package:lib", Site: "app/a.go:3"},
			{From: "package:app", To: "package:lib", Site: "app/a_test.go:3"},
			{From: "package:app", To: "fmt"},
			{From: "file:app/n.test.ts", To: "file:lib/l.ts"},
		},
		CallFacts: []CallFact{
			{From: "file:app/a.ts#f", To: "file:lib/l.ts#g"},
			{From: "file:app/a.test.ts#f", To: "file:lib/l.ts#g"},
			{From: "file:app/a.ts#f", To: "file:lib/l.test.ts#g"},
			{From: "file:app/a.ts#f", To: "(PrismaClient).findMany"},
		},
		ReachabilityFacts: []ReachabilityFact{
			{ID: "ok", Source: "file:app/a.ts#f", Sink: "(PrismaClient).findMany", Path: []ReachabilityStep{{NodeID: "file:app/a.ts#f"}, {NodeID: "file:lib/l.ts#g"}}},
			{ID: "source", Source: "file:app/a.test.ts#f", Sink: "(PrismaClient).findMany"},
			{ID: "sink", Source: "file:app/a.ts#f", Sink: "file:lib/l.test.ts#g"},
			{ID: "step", Source: "file:app/a.ts#f", Sink: "(PrismaClient).findMany", Path: []ReachabilityStep{{NodeID: "file:app/a.ts#f"}, {NodeID: "file:lib/l.test.ts#g"}}},
		},
		RootScopes: []RootScope{{
			Root: ".", CandidateFiles: 4, AnalyzedFiles: 3,
			AnalyzedPaths:   []string{"app/a.ts", "app/a.test.ts", "lib/l.ts"},
			UnanalyzedPaths: []string{"app/b.test.ts"},
			UnlistedPaths:   []string{"app/c.test.ts", "app/c.ts"},
		}},
	}
}

func TestOnlyTheFilesTheProductionScopeKeepsStayInTheModel(t *testing.T) {
	got := ModelInScope(scopeFilterModel(), isTestPath, false)

	if want := []string{"app/a.ts", "app/a.go"}; !reflect.DeepEqual(filePaths(got.Files), want) {
		t.Errorf("files %v, want %v", filePaths(got.Files), want)
	}
	if want := []string{"app/a.go"}; !reflect.DeepEqual(got.Packages[0].Files, want) {
		t.Errorf("package files %v, want %v", got.Packages[0].Files, want)
	}
	wantEdges := []ImportEdge{
		{From: "file:app/a.ts", To: "file:lib/l.ts", Site: "app/a.ts:1"},
		{From: "file:app/a.ts", To: "file:lib/l.test.ts", Site: "app/a.ts:2"},
		{From: "package:app", To: "package:lib", Site: "app/a.go:3"},
		{From: "package:app", To: "fmt"},
	}
	if !reflect.DeepEqual(got.ImportEdges, wantEdges) {
		t.Errorf("edges %+v, want %+v: an importer and a Go site that are tests are each left out, an importee that is a test is kept, and an edge with no site stays", got.ImportEdges, wantEdges)
	}
	wantCalls := []CallFact{{From: "file:app/a.ts#f", To: "file:lib/l.ts#g"}, {From: "file:app/a.ts#f", To: "file:lib/l.test.ts#g"}, {From: "file:app/a.ts#f", To: "(PrismaClient).findMany"}}
	if !reflect.DeepEqual(got.CallFacts, wantCalls) {
		t.Errorf("calls %+v, want %+v: a call made in a test file is left out, a call into one stays, and a sink with no file stays", got.CallFacts, wantCalls)
	}
	var reachable []string
	for _, fact := range got.ReachabilityFacts {
		reachable = append(reachable, fact.ID)
	}
	if want := []string{"ok", "sink", "step"}; !reflect.DeepEqual(reachable, want) {
		t.Errorf("reachability %v, want %v: a fact whose source is in a test file is left out, and one that only passes through, or ends in, a test file stays", reachable, want)
	}
}
