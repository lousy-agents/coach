package projectmodel

import (
	"reflect"
	"testing"
)

func TestEachRootKeepsItsCountsConsistentWithTheFilesItKeeps(t *testing.T) {
	got := ModelInScope(scopeFilterModel(), isTestPath, false).RootScopes[0]

	if want := []string{"app/a.ts", "lib/l.ts"}; !reflect.DeepEqual(got.AnalyzedPaths, want) {
		t.Errorf("analyzed paths %v, want %v", got.AnalyzedPaths, want)
	}
	if len(got.UnanalyzedPaths) != 0 || !reflect.DeepEqual(got.UnlistedPaths, []string{"app/c.ts"}) {
		t.Errorf("unanalyzed %v, unlisted %v", got.UnanalyzedPaths, got.UnlistedPaths)
	}
	if got.AnalyzedFiles != 2 || got.CandidateFiles != 2 {
		t.Errorf("analyzed %d and candidate %d, want 2 and 2: one test file analyzed and one not leave both counts", got.AnalyzedFiles, got.CandidateFiles)
	}
}

func TestTheAllScopeAndNoClassifierLeaveTheModelAsItIs(t *testing.T) {
	model := scopeFilterModel()

	if got := ModelInScope(model, isTestPath, true); !reflect.DeepEqual(got, model) {
		t.Errorf("--scope all changed the model")
	}
	if got := ModelInScope(model, nil, false); !reflect.DeepEqual(got, model) {
		t.Errorf("no classifier changed the model")
	}
}

func TestFilteringTheModelDoesNotChangeTheOneItWasGiven(t *testing.T) {
	model := scopeFilterModel()
	before := scopeFilterModel()

	ModelInScope(model, isTestPath, false)

	if !reflect.DeepEqual(model, before) {
		t.Errorf("the input model was changed")
	}
}
