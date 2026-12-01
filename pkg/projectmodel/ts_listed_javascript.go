package projectmodel

import (
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/lousy-agents/coach/pkg/domain"
)

// The JavaScript side of the rule in ts_unlisted_first_party.go (#1065): a JavaScript-family file that a project lists
// is a first-party source Coach does not analyse, so the model that carries it is incomplete. "Listed" is the project's
// own rootFiles, never a walk of the filesystem: a file an import reaches is not listed, and neither is one an include
// leaves out. The sidecar names the listed files per root; what counts, the cause and its counts live here.

// firstPartyListedJavaScript returns scopes with each root's listed JavaScript paths narrowed to the first-party
// sources in scope. It copies a scope it changes, because the caller's slice is the sidecar response's.
func firstPartyListedJavaScript(scopes []RootScope, rules sourceScope) []RootScope {
	narrowed := make([]RootScope, len(scopes))
	for i, scope := range scopes {
		narrowed[i] = scope
		narrowed[i].ListedJavaScriptPaths = narrowedTo(scope.ListedJavaScriptPaths, func(p string) bool {
			return rules.countsAsSource(scope.Root, p) && (rules.includesTests || !isJavaScriptTestPath(p))
		})
	}
	return narrowed
}

// listedJavaScriptDiagnostics is one cause per root that lists JavaScript, whatever the extensions. The message states
// the total, and Coverage.Counts the split.
func listedJavaScriptDiagnostics(scopes []RootScope) []Diagnostic {
	var diagnostics []Diagnostic
	for _, scope := range scopes {
		if len(scope.ListedJavaScriptPaths) == 0 {
			continue
		}
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagSourcesListedNotAnalysed,
			Message: listedJavaScriptMessage(len(scope.ListedJavaScriptPaths)),
			Path:    scope.Root,
		})
	}
	return diagnostics
}

func listedJavaScriptMessage(count int) string {
	if count == 1 {
		return "1 JavaScript file is part of this project and Coach analyses TypeScript only, so rules did not read it"
	}
	return fmt.Sprintf("%d JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them", count)
}

// withListedJavaScriptCounts adds one listed_<extension>_files count per extension, summed over the roots. An extension
// nothing lists has no key, and nothing listed returns counts as it came.
func withListedJavaScriptCounts(counts map[string]int, scopes []RootScope) map[string]int {
	perExtension := map[string]int{}
	for _, scope := range scopes {
		for _, p := range scope.ListedJavaScriptPaths {
			perExtension[listedJavaScriptCountKey(path.Ext(p))]++
		}
	}
	if len(perExtension) == 0 {
		return counts
	}
	merged := make(map[string]int, len(counts)+len(perExtension))
	for k, v := range counts {
		merged[k] = v
	}
	for k, v := range perExtension {
		merged[k] = v
	}
	return merged
}

func listedJavaScriptCountKey(extension string) string {
	return "listed_" + strings.TrimPrefix(extension, ".") + "_files"
}

// The JavaScript family names a test as #281 names a TypeScript one: a *.test or *.spec file of any of the four
// extensions, or any file under a __tests__ or __mocks__ directory. sourcescope's classifier names TypeScript files only
// and is not changed, so this rule applies the JavaScript names itself.
func isJavaScriptTestPath(p string) bool {
	stem := strings.TrimSuffix(path.Base(p), path.Ext(p))
	if strings.HasSuffix(stem, ".test") || strings.HasSuffix(stem, ".spec") {
		return true
	}
	for _, directory := range strings.Split(path.Dir(p), "/") {
		if directory == "__tests__" || directory == "__mocks__" {
			return true
		}
	}
	return false
}

// listedJavaScriptTestSources is the JavaScript test files the projects list that production scope leaves out. It is zero
// under --scope all, where they are counted as any listed JavaScript is.
func listedJavaScriptTestSources(raw []RootScope, rules sourceScope) int {
	if rules.includesTests {
		return 0
	}
	left := map[string]bool{}
	for _, scope := range raw {
		for _, p := range scope.ListedJavaScriptPaths {
			if isJavaScriptTestPath(p) && !rules.underHiddenDirectory(scope.Root, p) {
				left[p] = true
			}
		}
	}
	return len(left)
}

// listedJavaScriptTestNote is the informational diagnostic that says production scope left listed JavaScript test files
// out, with the count that goes with it in Coverage.Counts. It is nil when there are none, and never changes `complete`.
func listedJavaScriptTestNote(count int) *Diagnostic {
	if count == 0 {
		return nil
	}
	subject := "1 JavaScript test file that a tsconfig.json lists"
	if count != 1 {
		subject = strconv.Itoa(count) + " JavaScript test files that a tsconfig.json lists"
	}
	return &Diagnostic{
		Code:    DiagTestSourcesListedNotAnalysed,
		Message: "Production scope leaves out " + subject + ", which does not affect this result. Coach analyses TypeScript only, so --scope all would report project coverage incomplete.",
	}
}

// listedJavaScriptOutcome is what the JavaScript a project lists adds to a model: the causes and the note, the counts with
// theirs, and whether the model is incomplete.
type listedJavaScriptOutcome struct {
	diagnostics []Diagnostic
	counts      map[string]int
	incomplete  bool
}

// listedJavaScriptOutcomeOf judges the listed JavaScript of raw, the sidecar's root scopes, and of narrowed, the same
// scopes cut to the first-party sources in scope. counts is the response's and is not changed.
func listedJavaScriptOutcomeOf(raw, narrowed []RootScope, counts map[string]int, rules sourceScope) listedJavaScriptOutcome {
	causes := listedJavaScriptDiagnostics(narrowed)
	outcome := listedJavaScriptOutcome{diagnostics: causes, counts: withListedJavaScriptCounts(counts, narrowed), incomplete: len(causes) > 0}
	left := listedJavaScriptTestSources(raw, rules)
	if note := listedJavaScriptTestNote(left); note != nil {
		outcome.diagnostics = append(outcome.diagnostics, *note)
		outcome.counts = withCount(outcome.counts, domain.CountTestSourcesListedNotAnalysed, left)
	}
	return outcome
}

func withCount(counts map[string]int, key string, value int) map[string]int {
	merged := make(map[string]int, len(counts)+1)
	for k, v := range counts {
		merged[k] = v
	}
	merged[key] = value
	return merged
}
