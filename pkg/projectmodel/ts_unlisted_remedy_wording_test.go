package projectmodel

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/pkg/domain"
)

// A remedy for TypeScript sources that no project lists leads with a tsconfig.json of its own that the build does not
// compile, because an edit to the build's tsconfig.json can break the build (#1150). These pins hold the wording of
// each message that names a tsconfig to that order.
const (
	separateTSConfigPhrase = "in a directory the build does not compile"
	subdirectoryPhrase     = "in a subdirectory rather than at the root of a directory your build compiles"
	leadingBuildEditPhrase = "to the include of the tsconfig.json that covers"
)

func TestTheRootRemedyWhenItsRootHasAProjectLeadsWithASeparateTSConfig(t *testing.T) {
	msg := rootSourcesUnlistedMessage("app", []string{"scripts/x.ts"}, true, false, "app/tsconfig.json")
	if strings.Contains(msg, leadingBuildEditPhrase) {
		t.Errorf("the root remedy leads with an edit to the build's tsconfig.json include: %s", msg)
	}
	if !strings.Contains(msg, separateTSConfigPhrase) {
		t.Errorf("the root remedy does not name a tsconfig.json the build does not compile first: %s", msg)
	}
}

func TestTheRootRemedyWithNoProjectNamesASubdirectoryTSConfig(t *testing.T) {
	msg := rootSourcesUnlistedMessage("app", []string{"scripts/x.ts"}, false, false, "")
	if !strings.Contains(msg, subdirectoryPhrase) {
		t.Errorf("the root remedy with no project does not warn against a tsconfig.json at a build's root: %s", msg)
	}
}

func TestTheLayerRemedyLeadsWithASeparateTSConfig(t *testing.T) {
	model := Model{Coverage: Coverage{Counts: map[string]int{"tsconfig_count": 1}}, RootScopes: []RootScope{{Root: ".", UnlistedPaths: []string{"scripts/x.ts"}, CandidateFiles: 1}}}
	policy := ProjectScopePolicy{Roots: []string{"."}, Layers: []ProjectScopePolicyLayer{{Name: "tooling", Prefixes: []string{"scripts"}}}}
	diagnostics := LayerSourceGapDiagnostics(model, policy, nil)
	if len(diagnostics) != 1 {
		t.Fatalf("want one layer diagnostic, got %+v", diagnostics)
	}
	msg := diagnostics[0].Message
	if strings.Contains(msg, leadingBuildEditPhrase) || !strings.Contains(msg, separateTSConfigPhrase) {
		t.Errorf("the layer remedy must name a separate tsconfig.json first: %s", msg)
	}
}

func TestTheTestSourcesNoteLeadsWithASeparateTSConfig(t *testing.T) {
	msg := testSourcesNote(3, 1).Message
	if !strings.Contains(msg, separateTSConfigPhrase) {
		t.Errorf("the test-sources note does not name a separate tsconfig.json first: %s", msg)
	}
}

func TestTheDomainFallbackMessagesLeadWithASeparateTSConfig(t *testing.T) {
	for _, code := range []string{domain.DiagRootSourcesUnlisted, domain.DiagLayerSourcesUnlisted, domain.DiagTestSourcesUnlisted} {
		msg := domain.DefaultDiagnosticMessage(code)
		if strings.Contains(msg, "add them to a tsconfig's include") || !strings.Contains(msg, separateTSConfigPhrase) {
			t.Errorf("%s fallback message does not name a separate tsconfig.json first: %s", code, msg)
		}
	}
}
