package projectmodel

import (
	"strings"
	"testing"

	"github.com/lousy-agents/coach/internal/projectbridge"
)

// A test file under node_modules, vendor, testdata or a dot directory is not counted as seen; one under __tests__ is.
func TestATestFileUnderADirectoryNoToolchainBuildsIsNotCountedAsSeen(t *testing.T) {
	files := []projectbridge.ProjectFile{{Path: "src/a.test.ts"}, {Path: ".gen/g.test.ts"}, {Path: "src/.cache/c.test.ts"}, {Path: "vendor/v.test.ts"}, {Path: "_tools/t.test.ts"}, {Path: "src/__tests__/c.ts"}}
	rules := sourceScope{testOnly: isTestOrTestsDir}
	raw := []RootScope{{Root: ".", UnlistedPaths: []string{"src/a.test.ts"}}}

	seen, unlisted := testSourceCounts(raw, files, rules)

	if seen != 2 || unlisted != 1 {
		t.Errorf("seen %d, unlisted %d; want 2 (a.test.ts and the __tests__ file) and 1", seen, unlisted)
	}
}

// The classifier is asked about a directory with the file's own extension, because test directories exist for
// TypeScript and not for Go: a Go file under __tests__ is hidden by the underscore, a TypeScript file under it is not.
func TestAGoFileUnderADirectoryNamedLikeATestDirectoryIsStillHiddenByTheUnderscore(t *testing.T) {
	classifier := func(p string) bool {
		if strings.HasSuffix(p, ".go") {
			return strings.HasSuffix(p, "_test.go")
		}
		return isTestOrTestsDir(p)
	}
	rules := sourceScope{testOnly: classifier, includesTests: true}

	if rules.countsAsSource(".", "pkg/__tests__/x.go") {
		t.Errorf("a Go file under __tests__ counts; want hidden by the underscore")
	}
	if !rules.countsAsSource(".", "pkg/__tests__/x.ts") {
		t.Errorf("a TypeScript file under __tests__ is hidden; want decided by the scope")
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

func TestAGoRootNamedWithAnUnderscoreDoesNotHideItsOwnFiles(t *testing.T) {
	rules := sourceScope{roots: []string{"_lib"}}

	if !rules.countsAsSource(rules.rootHolding("_lib/bad.go"), "_lib/bad.go") {
		t.Errorf("a file directly under a root named _lib is hidden; want counted")
	}
	if rules.countsAsSource(rules.rootHolding("_lib/_gen/bad.go"), "_lib/_gen/bad.go") {
		t.Errorf("a file under an underscore directory below the root counts; want hidden")
	}
}
