package projectmodel

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/domain"
)

const extendsRoutePhrase = "If it extends another tsconfig, give it its own exclude, because it otherwise inherits that config's exclude, which may be what leaves it out."

func TestTheDomainFallbackMessagesLeadWithASeparateTSConfig(t *testing.T) {
	for code, commitPhrase := range map[string]string{
		domain.DiagRootSourcesUnlisted:  commitFirstPhrase,
		domain.DiagLayerSourcesUnlisted: commitFirstPhrase,
		domain.DiagTestSourcesUnlisted:  commitNotePhrase,
	} {
		msg := domain.DefaultDiagnosticMessage(code)
		if !strings.Contains(msg, separateTSConfigPhrase) || !strings.Contains(msg, commitPhrase) {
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

func TestTheSeparateRouteSaysWhatToDoIfTheNewConfigExtendsAnother(t *testing.T) {
	root := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "app", CandidateFiles: 1, ListedFiles: 1, UnlistedPaths: []string{"app/scripts/x.ts"}}}, nil, nil)[0].Message
	layer := LayerSourceGapDiagnostics(Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{{Root: ".", UnlistedPaths: []string{"scripts/x.ts"}, CandidateFiles: 1}}}, ProjectScopePolicy{Roots: []string{"."}, Layers: []ProjectScopePolicyLayer{{Name: "tooling", Prefixes: []string{"scripts"}}}}, nil)[0].Message
	note := testSourcesNote(3, 1).Message
	commitPhrases := map[string]string{"root": commitFirstPhrase, "layer": commitFirstPhrase, "note": commitNotePhrase}
	for name, msg := range map[string]string{"root": root, "layer": layer, "note": note} {
		at := strings.Index(msg, extendsRoutePhrase)
		if at < 0 || at > strings.Index(msg, commitPhrases[name]) {
			t.Errorf("the %s remedy must say, before the commit sentence, what to do when the new config extends another: %s", name, msg)
		}
	}
}
