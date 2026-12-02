package projectmodel

import (
	"strings"
	"testing"
)

// A remedy for TypeScript sources that no project lists leads with a separate tsconfig.json under the root, which the
// build does not use, and says that Coach reads tsconfig files from the committed HEAD (#1150). These pins hold the
// wording to that order.
const (
	separateTSConfigPhrase = "add a separate tsconfig.json under the root, one your build does not use (for example in a tests or config directory; an include may use ../ to reach files outside it), whose include lists"
	commitFirstPhrase      = "Without --worktree, Coach reads tsconfig files from the committed HEAD, so an uncommitted tsconfig edit leaves this cause unchanged: commit the new or edited file before you rerun, or rerun with --worktree, which reads uncommitted edits."
	commitNotePhrase       = "Without --worktree, Coach reads tsconfig files from the committed HEAD, so an uncommitted tsconfig edit leaves this note unchanged: commit the new or edited file before you rerun, or rerun with --worktree, which reads uncommitted edits."
	leadingBuildEditPhrase = "to the include of the tsconfig.json that covers"
)

func TestTheRootRemedyWhenItsRootHasAProjectLeadsWithASeparateTSConfig(t *testing.T) {
	msg := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "app", CandidateFiles: 1, ListedFiles: 1, UnlistedPaths: []string{"app/scripts/x.ts"}}}, nil, nil)[0].Message
	if strings.Contains(msg, leadingBuildEditPhrase) || !strings.Contains(msg, separateTSConfigPhrase) || !strings.Contains(msg, commitFirstPhrase) {
		t.Errorf("the root remedy must lead with a separate tsconfig.json and say what a --baseline scan reads: %s", msg)
	}
}

func TestTheRootRemedyWithNoProjectNamesASeparateTSConfig(t *testing.T) {
	msg := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "app", UnlistedPaths: []string{"app/scripts/x.ts"}}}, nil, nil)[0].Message
	if !strings.Contains(msg, separateTSConfigPhrase) || strings.Contains(msg, "subdirectory") {
		t.Errorf("the root remedy with no project must name a separate tsconfig.json, not a subdirectory: %s", msg)
	}
}

func TestTheLayerRemedyLeadsWithASeparateTSConfigAndNamesNoConfig(t *testing.T) {
	model := Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{{Root: ".", UnlistedPaths: []string{"scripts/x.ts"}, CandidateFiles: 1}}}
	policy := ProjectScopePolicy{Roots: []string{"."}, Layers: []ProjectScopePolicyLayer{{Name: "tooling", Prefixes: []string{"scripts"}}}}
	diagnostics := LayerSourceGapDiagnostics(model, policy, nil)
	if len(diagnostics) != 1 {
		t.Fatalf("want one layer diagnostic, got %+v", diagnostics)
	}
	msg := diagnostics[0].Message
	if !strings.Contains(msg, separateTSConfigPhrase) || !strings.Contains(msg, commitFirstPhrase) || strings.Contains(msg, "not named here") || strings.Contains(msg, "The config for the layer's files") {
		t.Errorf("the layer remedy must lead with a separate tsconfig.json and print no config sentence: %s", msg)
	}
}

func TestTheTestSourcesNoteSaysNoActionAtTheDefaultScopeAndEndsWithTheScan(t *testing.T) {
	msg := testSourcesNote(3, 1).Message
	if !strings.HasPrefix(msg, "No action is needed at the default scope.") || !strings.HasSuffix(msg, "Then scan with --scope all.") {
		t.Errorf("the test-sources note must lead with no action at the default scope and end with the scan: %s", msg)
	}
	if !strings.Contains(msg, separateTSConfigPhrase) || !strings.Contains(msg, commitFirstPhrase) {
		t.Errorf("the test-sources note must name a separate tsconfig.json and the committed-HEAD rule: %s", msg)
	}
}
