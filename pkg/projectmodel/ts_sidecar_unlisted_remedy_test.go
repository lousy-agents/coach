package projectmodel

import (
	"strings"
	"testing"
)

// The remedy follows whether any project lists a file of the root: a root whose own config reaches its unlisted files
// names that config, and a root with no project names none. Each message leads with a separate tsconfig.json (#1150).
func TestTheRemedyFollowsWhetherAnyProjectListsAFileOfTheRoot(t *testing.T) {
	covered := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", ListedFiles: 1, UnlistedPaths: []string{"src/e.ts"}}}, nil, map[string][]byte{"src/tsconfig.json": []byte(`{"include":["."]}`)})
	uncovered := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "b", UnlistedPaths: []string{"b/y.ts"}}}, nil, nil)

	if !strings.Contains(covered[0].Message, separateTSConfigPhrase) || !strings.Contains(covered[0].Message, "Your build's config for the root is src/tsconfig.json") || strings.Contains(covered[0].Message, "findings are missing") {
		t.Errorf("covered root: %q; want a separate tsconfig.json first, the build's config named, and no missing findings", covered[0].Message)
	}
	if !strings.Contains(uncovered[0].Message, separateTSConfigPhrase) || !strings.Contains(uncovered[0].Message, "findings are missing") {
		t.Errorf("uncovered root: %q; want a separate tsconfig.json and the missing findings said", uncovered[0].Message)
	}
}

// The remedy that offers the default scope is said only when an unlisted file is a test file, and the paths are bounded.
func TestTheCauseNamesThreePathsAndOffersTheScopeOnlyForATestFile(t *testing.T) {
	paths := []string{"a.ts", "b.ts", "c.test.ts", "d.ts"}
	isTest := func(p string) bool { return strings.HasSuffix(p, ".test.ts") }

	with := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", CandidateFiles: 1, UnlistedPaths: paths}}, isTest, nil)[0].Message
	without := rootSourcesUnlistedDiagnostics([]RootScope{{Root: "src", CandidateFiles: 1, UnlistedPaths: paths[:2]}}, isTest, nil)[0].Message

	if !strings.Contains(with, "(a.ts, b.ts, c.test.ts and 1 more)") {
		t.Errorf("message %q does not name three paths and the rest", with)
	}
	if !strings.Contains(with, "To accept them as unanalysed, scan with --scope production instead.") || strings.Contains(without, "--scope") {
		t.Errorf("the opt-out is wrong: with %q, without %q", with, without)
	}
}
