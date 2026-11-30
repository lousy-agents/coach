package projectmodel

import (
	"strconv"
	"strings"

	"github.com/lousy-agents/coach/internal/projectbridge"
	"github.com/lousy-agents/coach/pkg/domain"
)

// The rule (#1065, the owner's ruling on #1031 row 3): a first-party source in scope that the project's source resolver
// did not list makes the model incomplete. The only resolver today is a tsconfig, which the sidecar reads, and it
// reports what it left out as each root's UnlistedPaths. Everything that decides which of those count lives here, so a
// second resolver fills the same paths and reuses the rule.

// sourceScope is what the requested scan scope makes a first-party source. testOnly is the classifier for test files
// (#281), decided before and independently of any resolver. includesTests is --scope all: under production a test file
// is out of scope, so its absence is not a gap.
type sourceScope struct {
	testOnly      func(path string) bool
	includesTests bool
}

func (s sourceScope) isTest(p string) bool { return s.testOnly != nil && s.testOnly(p) }

func (s sourceScope) inScope(p string) bool { return s.includesTests || !s.isTest(p) }

// typeScriptSourceCounts is whether an unlisted TypeScript path is a first-party source in scope. A test file is decided
// by the scope alone, before any directory name: a `__tests__` directory starts with an underscore and is still where
// tests live. A directory that no toolchain reads (node_modules, vendor, testdata, a dot directory) hides any file.
func (s sourceScope) typeScriptSourceCounts(root, p string) bool {
	if s.isTest(p) {
		return s.includesTests && !underDirectoryNamed(root, p, isNeverReadDirectoryName)
	}
	return !underDirectoryNamed(root, p, isUnreadDirectoryName)
}

// sourceResolverOpened is whether the resolver opened any project. When it opened none, every source is unlisted and the
// resolver's own "none found" cause (`ts_no_project_config`) already says so, so the unlisted causes stay silent.
func sourceResolverOpened(counts map[string]int) bool {
	return counts["tsconfig_count"] > 0
}

// firstPartyUnlisted returns scopes with each root's unlisted paths narrowed to the first-party sources in scope. It
// copies a scope it changes, because the caller's slice is the sidecar response's.
func firstPartyUnlisted(scopes []RootScope, rules sourceScope) []RootScope {
	narrowed := make([]RootScope, len(scopes))
	for i, scope := range scopes {
		narrowed[i] = scope
		narrowed[i].UnlistedPaths = narrowedTo(scope.UnlistedPaths, func(p string) bool {
			return rules.typeScriptSourceCounts(scope.Root, p)
		})
	}
	return narrowed
}

func narrowedTo(paths []string, keep func(path string) bool) []string {
	var kept []string
	for _, p := range paths {
		if keep(p) {
			kept = append(kept, p)
		}
	}
	return kept
}

// testSourceCounts is the test files under the declared roots, and those among them that no resolver lists, as the
// scope leaves them out. Both are zero when the scope includes tests, where they are in scope and counted as any source.
func testSourceCounts(raw []RootScope, files []projectbridge.ProjectFile, rules sourceScope) (seen, unlisted int) {
	if rules.includesTests || rules.testOnly == nil {
		return 0, 0
	}
	seenPaths, unlistedPaths := map[string]bool{}, map[string]bool{}
	for _, scope := range raw {
		for _, file := range files {
			if isTypeScriptSource(file.Path) && withinRoot(scope.Root, file.Path) && rules.isTest(file.Path) && !underDirectoryNamed(scope.Root, file.Path, isNeverReadDirectoryName) {
				seenPaths[file.Path] = true
			}
		}
		for _, p := range scope.UnlistedPaths {
			if rules.isTest(p) && !underDirectoryNamed(scope.Root, p, isNeverReadDirectoryName) {
				unlistedPaths[p] = true
			}
		}
	}
	return len(seenPaths), len(unlistedPaths)
}

func isTypeScriptSource(p string) bool {
	return strings.HasSuffix(p, ".ts") || strings.HasSuffix(p, ".tsx")
}

func withinRoot(root, p string) bool {
	return root == "." || root == "" || p == root || strings.HasPrefix(p, strings.TrimSuffix(root, "/")+"/")
}

// underUnreadDirectory is whether p sits under a directory below root that the Go tool does not read: a never-read
// directory, or one whose name starts with an underscore.
func underUnreadDirectory(root, p string) bool {
	return underDirectoryNamed(root, p, isUnreadDirectoryName)
}

// underDirectoryNamed is whether p sits under a directory below root whose name satisfies hides. The directories of root
// itself and above it are not judged, so a root named `_lib` does not excuse everything in it.
func underDirectoryNamed(root, p string, hides func(name string) bool) bool {
	relative := p
	if root != "." && root != "" {
		relative = strings.TrimPrefix(p, strings.TrimSuffix(root, "/")+"/")
	}
	directory, rest, found := strings.Cut(relative, "/")
	for found {
		if hides(directory) {
			return true
		}
		directory, rest, found = strings.Cut(rest, "/")
	}
	return false
}

func isUnreadDirectoryName(name string) bool {
	return isNeverReadDirectoryName(name) || strings.HasPrefix(name, "_")
}

// isNeverReadDirectoryName is a directory that no toolchain here reads, whatever the file in it is.
func isNeverReadDirectoryName(name string) bool {
	return name == "node_modules" || name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".")
}

// testSourcesNote is the informational diagnostic that says the scope left unlisted test files out, and the counts that
// go with it in Coverage.Counts. It is nil when no test file is unlisted. It never changes `complete`.
func testSourcesNote(seen, unlisted int) *Diagnostic {
	if unlisted == 0 {
		return nil
	}
	subject, verb := testFilesPhrase(seen)
	listed := "are"
	if unlisted == 1 {
		listed = "is"
	}
	return &Diagnostic{
		Code: DiagTestSourcesUnlisted,
		Message: subject + " under the policy's roots " + verb + " outside this scan because the scope is production; " +
			strconv.Itoa(unlisted) + " of them " + listed + " listed by no tsconfig.json read in this scan, so --scope all would report this analysis incomplete. " +
			"To count them, list them in a tsconfig.json and scan with --scope all.",
	}
}

func testFilesPhrase(count int) (subject, verb string) {
	if count == 1 {
		return "1 test file", "is"
	}
	return strconv.Itoa(count) + " test files", "are"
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
