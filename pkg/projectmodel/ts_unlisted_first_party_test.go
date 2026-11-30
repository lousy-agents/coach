package projectmodel

import (
	"strconv"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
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
