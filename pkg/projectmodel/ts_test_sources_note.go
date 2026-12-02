package projectmodel

import (
	"strconv"

	"github.com/lousy-agents/coach/internal/projectbridge"
	"github.com/lousy-agents/coach/pkg/domain"
)

// Under --scope production a test file is out of scope, so its absence from the analysis is not a gap. Nothing about it
// changes `complete`, but the reader of `complete: true` should know what the scope left out; this is that note.

// testSourceCounts is the test files under the declared roots, and those among them that no resolver lists, as the
// scope leaves them out. Both are zero when the scope includes tests, where they are in scope and counted as any source.
func testSourceCounts(raw []RootScope, files []projectbridge.ProjectFile, rules sourceScope) (seen, unlisted int) {
	if rules.includesTests || rules.testOnly == nil {
		return 0, 0
	}
	seenPaths, unlistedPaths := map[string]bool{}, map[string]bool{}
	for _, scope := range raw {
		for _, p := range testFilesUnder(scope.Root, files, rules) {
			seenPaths[p] = true
		}
		for _, p := range narrowedTo(scope.UnlistedPaths, func(p string) bool { return isTestSource(scope.Root, p, rules) }) {
			unlistedPaths[p] = true
		}
	}
	return len(seenPaths), len(unlistedPaths)
}

// isTestSource is a test file that a toolchain would build from, which is what the scope leaves out under production.
func isTestSource(root, p string, rules sourceScope) bool {
	return rules.isTest(p) && !isDeclarationFile(p) && !rules.underHiddenDirectory(root, p)
}

func testFilesUnder(root string, files []projectbridge.ProjectFile, rules sourceScope) []string {
	var paths []string
	for _, file := range files {
		if isTypeScriptSource(file.Path) && withinRoot(root, file.Path) && isTestSource(root, file.Path, rules) {
			paths = append(paths, file.Path)
		}
	}
	return paths
}

// testSourcesNote is the informational diagnostic that says the scope left unlisted test files out, and the counts that
// go with it in Coverage.Counts. It is nil when no test file is unlisted. It never changes `complete`.
func testSourcesNote(seen, unlisted int) *Diagnostic {
	if unlisted == 0 {
		return nil
	}
	subject := "1 test file"
	if seen != 1 {
		subject = strconv.Itoa(seen) + " test files"
	}
	listed := strconv.Itoa(unlisted) + " of them are"
	if unlisted == 1 {
		listed = "1 of them is"
	}
	return &Diagnostic{
		Code: DiagTestSourcesUnlisted,
		Message: "Production scope leaves out " + subject + " under the policy's roots, which does not affect this result. " +
			listed + " listed by no tsconfig.json read in this scan, so --scope all would report project coverage incomplete. " +
			"To analyse them, add a tsconfig.json in a directory the build does not compile, in the directory that holds them, whose include lists them. " + commitFirst + " " + buildConsequence + " Check first whether the build's tsconfig.json also drives your build.",
	}
}

func withTestSourceCounts(counts map[string]int, seen, unlisted int) map[string]int {
	merged := make(map[string]int, len(counts)+2)
	for k, v := range counts {
		merged[k] = v
	}
	merged[domain.CountTestSourcesSeen] = seen
	merged[domain.CountTestSourcesUnlisted] = unlisted
	return merged
}
