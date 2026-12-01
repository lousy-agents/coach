package projectmodel

import (
	"fmt"
	"path"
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
		return "1 JavaScript file is part of this project and Coach analyses TypeScript only, so rules did not read it. " + domain.ListedJavaScriptRemedy
	}
	return fmt.Sprintf("%d JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them. %s", count, domain.ListedJavaScriptRemedy)
}

// withListedJavaScriptCounts adds one listed_<extension>_files count per extension, summed over the roots. An extension
// nothing lists has no key, and nothing listed returns counts as it came.
func withListedJavaScriptCounts(counts map[string]int, scopes []RootScope) map[string]int {
	perExtension := map[string]int{}
	for p := range distinctListedPaths(scopes) {
		perExtension[listedJavaScriptCountKey(path.Ext(p))]++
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

// distinctListedPaths is each listed JavaScript path once. A file under nested roots is listed by the project of each root
// that holds it, and is still one file.
func distinctListedPaths(scopes []RootScope) map[string]bool {
	distinct := map[string]bool{}
	for _, scope := range scopes {
		for _, p := range scope.ListedJavaScriptPaths {
			distinct[p] = true
		}
	}
	return distinct
}

func listedJavaScriptCountKey(extension string) string {
	return "listed_" + strings.TrimPrefix(extension, ".") + "_files"
}
