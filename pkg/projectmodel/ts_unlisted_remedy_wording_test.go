package projectmodel

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/domain"
)

// A remedy for TypeScript sources that no project lists leads with a separate tsconfig.json under the root, which the
// build does not use, and says that Coach reads tsconfig files from the committed HEAD (#1150). These pins hold the
// wording to that order.
const (
	separateTSConfigPhrase = "add a separate tsconfig.json under the root, one your build does not use (for example in a tests or config directory; an include may use ../ to reach files outside it), whose include lists"
	commitFirstPhrase      = "Without --worktree, Coach reads tsconfig files from the committed HEAD, so commit the new or edited file before you rerun, or rerun with --worktree."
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

func TestTheDomainFallbackMessagesLeadWithASeparateTSConfig(t *testing.T) {
	for _, code := range []string{domain.DiagRootSourcesUnlisted, domain.DiagLayerSourcesUnlisted, domain.DiagTestSourcesUnlisted} {
		msg := domain.DefaultDiagnosticMessage(code)
		if !strings.Contains(msg, separateTSConfigPhrase) || !strings.Contains(msg, commitFirstPhrase) {
			t.Errorf("%s fallback message does not name a separate tsconfig.json and the committed-HEAD rule: %s", code, msg)
		}
	}
}

func TestTheOptOutIsSaidBeforeTheRouteForATestFile(t *testing.T) {
	isTest := func(p string) bool { return strings.HasSuffix(p, ".test.ts") }
	msg := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", CandidateFiles: 1, UnlistedPaths: []string{"src/a.test.ts", "src/b.ts"}}}, isTest, nil)[0].Message
	optOut, route := strings.Index(msg, "To accept"), strings.Index(msg, "To analyse")
	if optOut < 0 || route < 0 || optOut > route {
		t.Errorf("the root remedy must say the scope opt-out before the separate tsconfig route: %s", msg)
	}

	model := Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{{Root: "src", CandidateFiles: 1, UnlistedPaths: []string{"src/tooling/a.test.ts"}}}}
	policy := ProjectScopePolicy{Roots: []string{"src"}, Layers: []ProjectScopePolicyLayer{{Name: "tooling", Prefixes: []string{"src/tooling"}}}}
	layer := LayerSourceGapDiagnostics(model, policy, isTest)
	if len(layer) != 1 {
		t.Fatalf("want one layer diagnostic, got %+v", layer)
	}
	optOut, route = strings.Index(layer[0].Message, "To accept"), strings.Index(layer[0].Message, "To analyse")
	if optOut < 0 || route < 0 || optOut > route {
		t.Errorf("the layer remedy must say the scope opt-out before the separate tsconfig route: %s", layer[0].Message)
	}
}

const extendsRoutePhrase = "If it extends another tsconfig, give it its own exclude, because it otherwise inherits that config's exclude, which may be what leaves it out."

func TestTheSeparateRouteSaysWhatToDoIfTheNewConfigExtendsAnother(t *testing.T) {
	root := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "app", CandidateFiles: 1, ListedFiles: 1, UnlistedPaths: []string{"app/scripts/x.ts"}}}, nil, nil)[0].Message
	layer := LayerSourceGapDiagnostics(Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{{Root: ".", UnlistedPaths: []string{"scripts/x.ts"}, CandidateFiles: 1}}}, ProjectScopePolicy{Roots: []string{"."}, Layers: []ProjectScopePolicyLayer{{Name: "tooling", Prefixes: []string{"scripts"}}}}, nil)[0].Message
	note := testSourcesNote(3, 1).Message
	for name, msg := range map[string]string{"root": root, "layer": layer, "note": note} {
		at := strings.Index(msg, extendsRoutePhrase)
		if at < 0 || at > strings.Index(msg, commitFirstPhrase) {
			t.Errorf("the %s remedy must say, before the commit sentence, what to do when the new config extends another: %s", name, msg)
		}
	}
}
