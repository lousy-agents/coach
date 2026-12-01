package projectmodel

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

// A test file under node_modules or a dot directory is not counted as seen; one under vendor, testdata, an underscore
// directory or __tests__ is, because TypeScript hides only what tsc skips.
func TestATestFileUnderADirectoryTscSkipsIsNotCountedAsSeen(t *testing.T) {
	files := []projectbridge.ProjectFile{{Path: "src/a.test.ts"}, {Path: ".gen/g.test.ts"}, {Path: "src/.cache/c.test.ts"}, {Path: "node_modules/p/n.test.ts"}, {Path: "vendor/v.test.ts"}, {Path: "_tools/t.test.ts"}, {Path: "src/__tests__/c.ts"}, {Path: "types/x.d.ts"}, {Path: "src/__tests__/t.d.ts"}}
	rules := sourceScope{testOnly: isTestOrTestsDir, hides: isTypeScriptSkippedDirectory}
	raw := []RootScope{{Root: ".", UnlistedPaths: []string{"src/a.test.ts"}}}

	seen, unlisted := testSourceCounts(raw, files, rules)

	if seen != 4 || unlisted != 1 {
		t.Errorf("seen %d, unlisted %d; want 4 (a.test.ts, vendor, _tools, __tests__; a declaration file under __tests__ is not a test source) and 1", seen, unlisted)
	}
}

func TestTheRootHoldingAFileIsTheLongestDeclaredRootOrTheRepositoryRoot(t *testing.T) {
	rules := sourceScope{roots: []string{"svc", "svc/_inner", "./lib/"}}
	cases := map[string]string{
		"svc/a.go":        "svc",
		"svc/_inner/b.go": "svc/_inner",
		"lib/c.go":        "lib",
		"other/d.go":      ".",
		"svcx/e.go":       ".",
	}
	for file, want := range cases {
		if got := rules.rootHolding(file); got != want {
			t.Errorf("rootHolding(%q) = %q; want %q", file, got, want)
		}
	}
	if got := (sourceScope{}).rootHolding("a.go"); got != "." {
		t.Errorf("with no declared root, rootHolding = %q; want the repository root", got)
	}
}

// Go keeps the Go tool's own list: vendor, testdata, node_modules, dot and underscore directories hide a file, a test file
// among them, and only below the declared root.
func TestGoHidesTheGoToolsDirectoriesBelowTheDeclaredRoot(t *testing.T) {
	classifier := func(p string) bool { return strings.HasSuffix(p, "_test.go") }
	rules := sourceScope{testOnly: classifier, includesTests: true, hides: isGoIgnoredDirectory, roots: []string{"_lib"}}
	cases := map[string]bool{
		"_lib/bad.go":            true,
		"_lib/_gen/bad.go":       false,
		"_lib/x_test.go":         true,
		"_lib/_tools/x_test.go":  false,
		"_lib/vendor/v.go":       false,
		"_lib/node_modules/n.go": false,
	}
	for file, counts := range cases {
		if got := rules.countsAsSource(rules.rootHolding(file), file); got != counts {
			t.Errorf("countsAsSource(%q) = %v; want %v", file, got, counts)
		}
	}
}
