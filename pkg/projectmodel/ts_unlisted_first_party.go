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

// SourceResolverConfigs is how many configurations the scan's source resolvers found. It is the one place that maps a
// resolver's own count to this rule, so a second resolver adds its count here and no caller changes. Zero means no
// resolver opened anything: every source is then unlisted, the resolver's own "none found" cause (`ts_no_project_config`
// today) already says so, and the unlisted causes stay silent. That state is never folded into "unlisted".
func SourceResolverConfigs(counts map[string]int) int {
	return counts["tsconfig_count"]
}

func sourceResolverOpened(counts map[string]int) bool { return SourceResolverConfigs(counts) > 0 }

// firstPartyUnlisted returns scopes with each root's unlisted paths narrowed to the first-party sources in scope. It
// copies a scope it changes, because the caller's slice is the sidecar response's.
func firstPartyUnlisted(scopes []RootScope, rules sourceScope) []RootScope {
	narrowed := make([]RootScope, len(scopes))
	for i, scope := range scopes {
		narrowed[i] = scope
		narrowed[i].UnlistedPaths = narrowedTo(scope.UnlistedPaths, func(p string) bool {
			return rules.inScope(p)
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
			if isTypeScriptSource(file.Path) && withinRoot(scope.Root, file.Path) && rules.isTest(file.Path) && !underDotDirectory(file.Path) {
				seenPaths[file.Path] = true
			}
		}
		for _, p := range scope.UnlistedPaths {
			if rules.isTest(p) {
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
