package projectmodel

import (
	"strconv"
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

func isTestFile(path string) bool { return strings.HasSuffix(path, ".test.ts") }

func isTestOrTestsDir(path string) bool {
	return isTestFile(path) || strings.HasPrefix(path, "__tests__/") || strings.Contains(path, "/__tests__/")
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
// flips alone: the classifier, the scope, the declaration file, and the two directories tsc skips. TypeScript hides nothing else.
func TestOnlyAFirstPartyUnlistedSourceInScopeCountsAndMakesTheModelIncomplete(t *testing.T) {
	cases := []firstPartyCase{
		{"a first-party source", isTestFile, false, ".", []string{"lib/b.ts"}, 1},
		{"a test file under production", isTestFile, false, ".", []string{"lib/b.test.ts"}, 0},
		{"a test file under all", isTestFile, true, ".", []string{"lib/b.test.ts"}, 1},
		{"a test file and a first-party one under production", isTestFile, false, ".", []string{"lib/b.ts", "lib/b.test.ts"}, 1},
		{"a test file and a first-party one under all", isTestFile, true, ".", []string{"lib/b.ts", "lib/b.test.ts"}, 2},
		{"a test file when nothing is classified a test", nil, false, ".", []string{"lib/b.test.ts"}, 1},
		{"a test under a __tests__ directory under production", isTestOrTestsDir, false, ".", []string{"src/__tests__/c.ts"}, 0},
		{"a test under a __tests__ directory under all", isTestOrTestsDir, true, ".", []string{"src/__tests__/c.ts"}, 1},
		{"a declaration file never counts", isTestFile, false, ".", []string{"types/api.d.ts"}, 0},
		{"a declaration file never counts under all", isTestFile, true, ".", []string{"types/api.d.ts"}, 0},
		{"a file under node_modules is skipped, as tsc skips it", isTestFile, false, ".", []string{"node_modules/p/n.ts"}, 0},
		{"a file under a dot directory is skipped, as tsc skips it", isTestFile, false, ".", []string{".gen/g.ts"}, 0},
		{"a test under a dot directory is skipped under all", isTestFile, true, ".", []string{".gen/g.test.ts"}, 0},
		{"a file under vendor is first-party", isTestFile, false, ".", []string{"lib/vendor/v.ts"}, 1},
		{"a file under testdata is first-party", isTestFile, false, ".", []string{"testdata/t.ts"}, 1},
		{"a file under an underscore directory is first-party", isTestFile, false, ".", []string{"lib/_gen/g.ts"}, 1},
		{"a file whose own name starts with an underscore is first-party", isTestFile, false, ".", []string{"lib/_b.ts"}, 1},
		{"a directory that only contains the name vendor is first-party", isTestFile, false, ".", []string{"lib/vendors/v.ts"}, 1},
		{"a test under vendor follows the scope: left out under production", isTestFile, false, ".", []string{"vendor/x.test.ts"}, 0},
		{"a test under vendor follows the scope: counted under all", isTestFile, true, ".", []string{"vendor/x.test.ts"}, 1},
		{"a test under an underscore directory follows the scope under all", isTestOrTestsDir, true, ".", []string{"_tools/x.test.ts"}, 1},
		{"a test directory under an underscore directory follows the scope under all", isTestOrTestsDir, true, ".", []string{"_tools/__tests__/c.ts"}, 1},
		{"a root named with an underscore counts its own files", isTestFile, false, "_lib", []string{"_lib/b.ts"}, 1},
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
