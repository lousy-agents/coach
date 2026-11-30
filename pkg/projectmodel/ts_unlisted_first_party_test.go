package projectmodel

import (
	"strconv"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
	"github.com/lousy-agents/coach/pkg/domain"
)

func isTestFile(path string) bool { return strings.HasSuffix(path, ".test.ts") }

func isTestOrTestsDir(path string) bool {
	return isTestFile(path) || strings.Contains(path, "/__tests__/")
}

type firstPartyCase struct {
	name          string
	testOnly      func(string) bool
	includesTests bool
	root          string
	unlisted      []string
	counted       int
}

// Only a first-party unlisted source in scope counts and makes the model incomplete (#1065). Each clause of the filter
// flips alone: the classifier and the scope. The sidecar already leaves out node_modules and dot directories; no other
// directory is excluded, so a file under vendor, testdata or an underscore directory is counted like any other.
func TestOnlyAFirstPartyUnlistedSourceInScopeCountsAndMakesTheModelIncomplete(t *testing.T) {
	cases := []firstPartyCase{
		{"a first-party source", isTestFile, false, ".", []string{"lib/b.ts"}, 1},
		{"a test file under production", isTestFile, false, ".", []string{"lib/b.test.ts"}, 0},
		{"a test file under all", isTestFile, true, ".", []string{"lib/b.test.ts"}, 1},
		{"a test file and a first-party one under production", isTestFile, false, ".", []string{"lib/b.ts", "lib/b.test.ts"}, 1},
		{"a test file and a first-party one under all", isTestFile, true, ".", []string{"lib/b.ts", "lib/b.test.ts"}, 2},
		{"a test file when nothing is classified a test", nil, false, ".", []string{"lib/b.test.ts"}, 1},
		{"a file under vendor is counted, as today", isTestFile, false, ".", []string{"lib/vendor/v.ts"}, 1},
		{"a file under an underscore directory is counted, as today", isTestFile, false, ".", []string{"lib/_gen/g.ts"}, 1},
		{"a test under a __tests__ directory under production", isTestOrTestsDir, false, ".", []string{"src/__tests__/c.ts"}, 0},
		{"a test under a __tests__ directory under all", isTestOrTestsDir, true, ".", []string{"src/__tests__/c.ts"}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, c.check)
	}
}

func (c firstPartyCase) check(t *testing.T) {
	model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{TestOnly: c.testOnly, IncludesTests: c.includesTests}, unlistedResponse(c.root, c.unlisted), nil)

	if model.Coverage.Complete != (c.counted == 0) {
		t.Errorf("complete = %v; want %v for %v", model.Coverage.Complete, c.counted == 0, c.unlisted)
	}
	causes := diagnosticsOf(model.Coverage, DiagRootSourcesUnlisted)
	if c.counted == 0 && len(causes) != 0 {
		t.Errorf("causes = %+v; want none", causes)
	}
	if c.counted > 0 && (len(causes) != 1 || !hasToken(causes[0].Message, itoaForTest(c.counted))) {
		t.Errorf("causes = %+v; want one that counts %d", causes, c.counted)
	}
}

func unlistedResponse(root string, unlisted []string) projectbridge.Response {
	return projectbridge.Response{
		Coverage:   projectbridge.Coverage{Complete: true, Counts: map[string]int{"tsconfig_count": 1}},
		RootScopes: []projectbridge.RootScopeFact{{Root: root, CandidateFiles: 1, AnalyzedFiles: 1, UnlistedPaths: unlisted}},
	}
}

func diagnosticsOf(coverage Coverage, code string) []Diagnostic {
	var found []Diagnostic
	for _, d := range coverage.Diagnostics {
		if d.Code == code {
			found = append(found, d)
		}
	}
	return found
}

func itoaForTest(n int) string { return strconv.Itoa(n) }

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

func TestTheInformationalDiagnosticIsAbsentWhereNoTestFileIsUnlistedOrTestsAreInScope(t *testing.T) {
	isTest := func(p string) bool { return strings.HasSuffix(p, ".test.ts") }
	files := []projectbridge.ProjectFile{{Path: "src/a.ts"}, {Path: "src/a.test.ts"}}
	cases := []struct {
		name     string
		opts     TSSidecarOptions
		unlisted []string
	}{
		{"every test file is listed", TSSidecarOptions{TestOnly: isTest}, nil},
		{"no test file exists", TSSidecarOptions{TestOnly: isTest}, []string{"src/x.ts"}},
		{"tests are in scope", TSSidecarOptions{TestOnly: isTest, IncludesTests: true}, []string{"src/a.test.ts"}},
		{"nothing is classified a test", TSSidecarOptions{}, []string{"src/a.test.ts"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			model := modelFromTSSidecarResponse(SnapshotMeta{}, c.opts, unlistedResponse(".", c.unlisted), files)

			if notes := diagnosticsOf(model.Coverage, DiagTestSourcesUnlisted); len(notes) != 0 {
				t.Errorf("notes = %+v; want none", notes)
			}
			if _, present := model.Coverage.Counts[domain.CountTestSourcesSeen]; present {
				t.Errorf("counts = %+v; want no test-source counts", model.Coverage.Counts)
			}
		})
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

// The remedy that offers the default scope is said only when an unlisted file is a test file, and the paths are bounded.
func TestTheCauseNamesThreePathsAndOffersTheScopeOnlyForATestFile(t *testing.T) {
	paths := []string{"a.ts", "b.ts", "c.test.ts", "d.ts"}

	with := rootSourcesUnlistedMessage("src", paths, true, true)
	without := rootSourcesUnlistedMessage("src", paths[:2], true, false)

	if !strings.Contains(with, "(a.ts, b.ts, c.test.ts and 1 more)") {
		t.Errorf("message %q does not name three paths and the rest", with)
	}
	if !strings.HasSuffix(with, " To accept them as unanalysed, scan with --scope production instead.") || strings.Contains(without, "--scope") {
		t.Errorf("the opt-out is wrong: with %q, without %q", with, without)
	}
	if !strings.Contains(without, "check first whether that file also drives your build") {
		t.Errorf("message %q does not warn that the tsconfig may drive the build", without)
	}
}

// A test file under a dot directory is not counted as seen, as the sidecar leaves such a source out of the unlisted set.
func TestATestFileUnderADotDirectoryIsNotCountedAsSeen(t *testing.T) {
	files := []projectbridge.ProjectFile{{Path: "src/a.test.ts"}, {Path: ".gen/g.test.ts"}, {Path: "src/.cache/c.test.ts"}}
	rules := sourceScope{testOnly: isTestFile}
	raw := []RootScope{{Root: ".", UnlistedPaths: []string{"src/a.test.ts"}}}

	seen, unlisted := testSourceCounts(raw, files, rules)

	if seen != 1 || unlisted != 1 {
		t.Errorf("seen %d, unlisted %d; want 1 and 1", seen, unlisted)
	}
}
