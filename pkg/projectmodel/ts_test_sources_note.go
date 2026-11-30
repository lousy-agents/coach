package projectmodel

import (
	"strconv"
	"strings"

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
		addTestFilesUnder(seenPaths, scope.Root, files, rules)
		addTestPaths(unlistedPaths, scope.UnlistedPaths, rules)
	}
	return len(seenPaths), len(unlistedPaths)
}

func addTestFilesUnder(into map[string]bool, root string, files []projectbridge.ProjectFile, rules sourceScope) {
	for _, file := range files {
		if isTypeScriptSource(file.Path) && withinRoot(root, file.Path) && rules.isTest(file.Path) && !underDotDirectory(file.Path) {
			into[file.Path] = true
		}
	}
}

func addTestPaths(into map[string]bool, paths []string, rules sourceScope) {
	for _, p := range paths {
		if rules.isTest(p) {
			into[p] = true
		}
	}
}

func isTypeScriptSource(p string) bool {
	return strings.HasSuffix(p, ".ts") || strings.HasSuffix(p, ".tsx")
}

func withinRoot(root, p string) bool {
	return root == "." || root == "" || p == root || strings.HasPrefix(p, strings.TrimSuffix(root, "/")+"/")
}

// underDotDirectory mirrors the sidecar's own rule that a source under a dot-prefixed directory is not unlisted
// (js/semantics/src/project-sidecar/analyze-roots.ts isDefaultIncluded), so a test file there is not counted as seen
// either. The sidecar never collects node_modules. No other directory is excluded: each language keeps the exclusion
// set it has, and the test classifier decides before any of them.
func underDotDirectory(p string) bool {
	for _, segment := range strings.Split(p, "/") {
		if strings.HasPrefix(segment, ".") {
			return true
		}
	}
	return false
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
			"To analyse them, list them in a tsconfig.json this scan reads; check first whether that file also drives your build.",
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
