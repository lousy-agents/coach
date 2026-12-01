package projectmodel

import (
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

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

	if diagnostics := LayerSourceGapDiagnostics(model, policy, nil); len(diagnostics) != 0 {
		t.Errorf("diagnostics = %+v; want none", diagnostics)
	}
}

// A repository where the resolver opened no project keeps its own distinct cause and gets no unlisted or test report.
func TestNoResolverOpenedStaysDistinctFromUnlisted(t *testing.T) {
	response := unlistedResponse(".", []string{"src/a.ts", "src/a.test.ts"})
	response.Coverage.Counts = map[string]int{"tsconfig_count": 0}
	files := []projectbridge.ProjectFile{{Path: "src/a.ts"}, {Path: "src/a.test.ts"}}

	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{TestOnly: isTestFile}, response, files)

	if len(diagnosticsOf(model.Coverage, DiagRootSourcesUnlisted)) != 0 || len(diagnosticsOf(model.Coverage, DiagTestSourcesUnlisted)) != 0 {
		t.Errorf("diagnostics = %+v; want neither unlisted report", model.Coverage.Diagnostics)
	}
}
