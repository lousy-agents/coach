package projectmodel

import (
	"strings"
	"testing"
)

// The remedy follows whether any project lists a file of the root: widen that project's include, or give the root one.
func TestTheRemedyFollowsWhetherAnyProjectListsAFileOfTheRoot(t *testing.T) {
	covered := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", ListedFiles: 1, UnlistedPaths: []string{"src/e.ts"}}}, nil, map[string][]byte{"src/tsconfig.json": []byte(`{"include":["."]}`)})
	uncovered := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "b", UnlistedPaths: []string{"b/y.ts"}}}, nil, nil)

	if !strings.Contains(covered[0].Message, "add a tsconfig.json in a directory the build does not compile") || !strings.Contains(covered[0].Message, "an edit to its include or exclude can change or break the build") || strings.Contains(covered[0].Message, "findings are missing") {
		t.Errorf("covered root: %q; want a separate tsconfig.json named first, the build's edit caveated, and no missing findings", covered[0].Message)
	}
	if !strings.Contains(uncovered[0].Message, "add a tsconfig.json in a subdirectory rather than at the root of a directory your build compiles, one whose include lists it") || !strings.Contains(uncovered[0].Message, "findings are missing") {
		t.Errorf("uncovered root: %q; want a tsconfig added and the missing findings said", uncovered[0].Message)
	}
}

// The remedy that offers the default scope is said only when an unlisted file is a test file, and the paths are bounded.
func TestTheCauseNamesThreePathsAndOffersTheScopeOnlyForATestFile(t *testing.T) {
	paths := []string{"a.ts", "b.ts", "c.test.ts", "d.ts"}

	with := rootSourcesUnlistedMessage("src", paths, true, true, "")
	without := rootSourcesUnlistedMessage("src", paths[:2], true, false, "")

	if !strings.Contains(with, "(a.ts, b.ts, c.test.ts and 1 more)") {
		t.Errorf("message %q does not name three paths and the rest", with)
	}
	if !strings.HasSuffix(with, " To accept them as unanalysed, scan with --scope production instead.") || strings.Contains(without, "--scope") {
		t.Errorf("the opt-out is wrong: with %q, without %q", with, without)
	}
	if !strings.Contains(without, "check first whether that config drives your build") {
		t.Errorf("message %q does not warn that the tsconfig may drive the build", without)
	}
}
