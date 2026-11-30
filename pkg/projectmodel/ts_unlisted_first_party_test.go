package projectmodel

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

func isTestFile(path string) bool { return strings.HasSuffix(path, ".test.ts") }

// Only a first-party unlisted source counts and flips `complete` (#1065). Each clause of the filter flips alone: the
// predicate, and each directory the toolchain does not read.
func TestOnlyAFirstPartyUnlistedSourceCountsAndMakesTheModelIncomplete(t *testing.T) {
	cases := []struct {
		name     string
		testOnly func(string) bool
		root     string
		unlisted []string
		counted  int
	}{
		{"a first-party source", isTestFile, ".", []string{"lib/b.ts"}, 1},
		{"a test_only file", isTestFile, ".", []string{"lib/b.test.ts"}, 0},
		{"a test_only file and a first-party one", isTestFile, ".", []string{"lib/b.ts", "lib/b.test.ts"}, 1},
		{"a test file when nothing is test_only", nil, ".", []string{"lib/b.test.ts"}, 1},
		{"a file under vendor", isTestFile, ".", []string{"lib/vendor/v.ts"}, 0},
		{"a file under testdata", isTestFile, ".", []string{"testdata/t.ts"}, 0},
		{"a file under an underscore directory", isTestFile, ".", []string{"lib/_gen/g.ts"}, 0},
		{"a file under node_modules", isTestFile, ".", []string{"node_modules/p/n.ts"}, 0},
		{"a file under a dot directory", isTestFile, ".", []string{".gen/g.ts"}, 0},
		{"a file whose own name starts with an underscore", isTestFile, ".", []string{"lib/_b.ts"}, 1},
		{"a file in a root whose own directory starts with an underscore", isTestFile, "_lib", []string{"_lib/b.ts"}, 1},
		{"a file under an underscore directory inside such a root", isTestFile, "_lib", []string{"_lib/_gen/g.ts"}, 0},
		{"a directory that only contains the name vendor", isTestFile, ".", []string{"lib/vendors/v.ts"}, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			response := projectbridge.Response{
				Coverage:   projectbridge.Coverage{Complete: true, Counts: map[string]int{"tsconfig_count": 1}},
				RootScopes: []projectbridge.RootScopeFact{{Root: c.root, CandidateFiles: 1, AnalyzedFiles: 1, UnlistedPaths: c.unlisted}},
			}

			model := modelFromTSSidecarResponse(SnapshotMeta{}, TSSidecarOptions{TestOnly: c.testOnly}, response, nil)

			if model.Coverage.Complete != (c.counted == 0) {
				t.Errorf("complete = %v; want %v for %v", model.Coverage.Complete, c.counted == 0, c.unlisted)
			}
			if c.counted == 0 && len(model.Coverage.Diagnostics) != 0 {
				t.Errorf("diagnostics = %+v; want none", model.Coverage.Diagnostics)
			}
			if c.counted > 0 && !strings.Contains(model.Coverage.Diagnostics[0].Message, strings.Fields(sourcesPhraseSubject(c.counted))[0]) {
				t.Errorf("message %q does not carry the count %d", model.Coverage.Diagnostics[0].Message, c.counted)
			}
		})
	}
}

func sourcesPhraseSubject(count int) string {
	subject, _, _ := sourcesPhrase(count)
	return subject
}
