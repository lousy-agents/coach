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
	if !strings.Contains(uncovered[0].Message, "add a tsconfig.json under the root") || !strings.Contains(uncovered[0].Message, "findings are missing") {
		t.Errorf("uncovered root: %q; want a tsconfig added and the missing findings said", uncovered[0].Message)
	}
}
