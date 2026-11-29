package projectmodel

import (
	"strings"
	"testing"
)

// The remedy follows whether any project lists a file of the root: widen that project's include, or give the root one.
func TestTheRemedyFollowsWhetherAnyProjectListsAFileOfTheRoot(t *testing.T) {
	covered, _ := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", ListedFiles: 1, UnlistedPaths: []string{"src/e.ts"}}})
	uncovered, _ := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "b", UnlistedPaths: []string{"b/y.ts"}}})

	if !strings.Contains(covered[0].Message, "widen the include") || strings.Contains(covered[0].Message, "findings are missing") {
		t.Errorf("covered root: %q; want the include widened and no missing findings", covered[0].Message)
	}
	if !strings.Contains(uncovered[0].Message, "add a tsconfig.json under the root") || !strings.Contains(uncovered[0].Message, "findings are missing") {
		t.Errorf("uncovered root: %q; want a tsconfig added and the missing findings said", uncovered[0].Message)
	}
}
