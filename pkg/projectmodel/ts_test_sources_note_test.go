package projectmodel

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
	"github.com/lousy-agents/coach/pkg/domain"
)

// Under production, test files that no resolver lists are reported by one informational diagnostic with counts, and
// never change `complete`.
func TestTestFilesNoResolverListsAreReportedOnceUnderProductionAndNeverChangeComplete(t *testing.T) {
	files := []projectbridge.ProjectFile{{Path: "src/a.ts"}, {Path: "src/a.test.ts"}, {Path: "src/b.test.ts"}, {Path: "src/__tests__/c.ts"}}
	isTest := func(p string) bool { return strings.HasSuffix(p, ".test.ts") || strings.Contains(p, "/__tests__/") }
	response := unlistedResponse(".", []string{"src/a.test.ts", "src/b.test.ts"})

	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{TestOnly: isTest}, response, files)

	if !model.Coverage.Complete {
		t.Errorf("complete = false; a test file is out of scope under production")
	}
	notes := diagnosticsOf(model.Coverage, DiagTestSourcesUnlisted)
	if len(notes) != 1 {
		t.Fatalf("notes = %+v; want one", notes)
	}
	if model.Coverage.Counts[domain.CountTestSourcesSeen] != 3 || model.Coverage.Counts[domain.CountTestSourcesUnlisted] != 2 {
		t.Errorf("counts = %+v; want 3 seen and 2 unlisted", model.Coverage.Counts)
	}
	if response.Coverage.Counts[domain.CountTestSourcesSeen] != 0 {
		t.Errorf("the response's own counts were written to: %+v", response.Coverage.Counts)
	}
}

type absenceCase struct {
	name     string
	opts     TSSidecarOptions
	unlisted []string
}

func (c absenceCase) check(t *testing.T) {
	files := []projectbridge.ProjectFile{{Path: "src/a.ts"}, {Path: "src/a.test.ts"}}

	model := modelFromTSSidecarResponse(SnapshotMeta{}, c.opts, unlistedResponse(".", c.unlisted), files)

	if notes := diagnosticsOf(model.Coverage, DiagTestSourcesUnlisted); len(notes) != 0 {
		t.Errorf("notes = %+v; want none", notes)
	}
	if _, present := model.Coverage.Counts[domain.CountTestSourcesSeen]; present {
		t.Errorf("counts = %+v; want no test-source counts", model.Coverage.Counts)
	}
}

func TestTheInformationalDiagnosticIsAbsentWhereNoTestFileIsUnlistedOrTestsAreInScope(t *testing.T) {
	cases := []absenceCase{
		{"every test file is listed", TSSidecarOptions{TestOnly: isTestFile}, nil},
		{"no test file exists", TSSidecarOptions{TestOnly: isTestFile}, []string{"src/x.ts"}},
		{"tests are in scope", TSSidecarOptions{TestOnly: isTestFile, IncludesTests: true}, []string{"src/a.test.ts"}},
		{"nothing is classified a test", TSSidecarOptions{}, []string{"src/a.test.ts"}},
	}
	for _, c := range cases {
		t.Run(c.name, c.check)
	}
}
