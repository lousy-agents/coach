package projectmodel

import (
	"strings"
	"testing"
)

// The remedy follows whether any project lists a file of the root: widen that project's include, or give the root one.
func TestTheRemedyFollowsWhetherAnyProjectListsAFileOfTheRoot(t *testing.T) {
	covered := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", ListedFiles: 1, UnlistedPaths: []string{"src/e.ts"}}}, nil)
	uncovered := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "b", UnlistedPaths: []string{"b/y.ts"}}}, nil)

	if !strings.Contains(covered[0].Message, "add it to the include of the tsconfig.json that covers the root") || strings.Contains(covered[0].Message, "findings are missing") {
		t.Errorf("covered root: %q; want it added to the include and no missing findings", covered[0].Message)
	}
	if !strings.Contains(uncovered[0].Message, "add a tsconfig.json under the root that includes it, or reference a config that does from a tsconfig.json under the root") || !strings.Contains(uncovered[0].Message, "findings are missing") {
		t.Errorf("uncovered root: %q; want a tsconfig added and the missing findings said", uncovered[0].Message)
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
