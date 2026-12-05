package projectmodel

import (
	"fmt"
	"sort"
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
		inScope := func(p string) bool {
			return rules.countsAsSource(scope.Root, p) && (rules.includesTests || !isJavaScriptTestPath(p))
		}
		narrowed[i].ListedJavaScriptPaths = narrowedTo(scope.ListedJavaScriptPaths, inScope)
		narrowed[i].ImportedJavaScriptPaths = narrowedTo(scope.ImportedJavaScriptPaths, inScope)
		narrowed[i].JavaScriptImporters = importersOfKept(scope.JavaScriptImporters, narrowed[i].ImportedJavaScriptPaths)
	}
	return narrowed
}

// listedJavaScriptDiagnostics is one cause per root that lists JavaScript, whatever the extensions. The message states
// the total and names the files, and Coverage.Counts holds the split.
func listedJavaScriptDiagnostics(scopes []RootScope) []Diagnostic {
	var diagnostics []Diagnostic
	for _, scope := range scopes {
		paths := append(append([]string{}, scope.ListedJavaScriptPaths...), scope.ImportedJavaScriptPaths...)
		if len(paths) == 0 {
			continue
		}
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagSourcesListedNotAnalysed,
			Message: listedJavaScriptMessage(paths, scope.JavaScriptImporters),
			Path:    scope.Root,
		})
	}
	return diagnostics
}

const namedJavaScriptFiles = 3

// listedJavaScriptMessage states the total of JavaScript files in the program under a root, names the first few, and says
// the limit. The sentence that counts the files comes first and stands alone.
func listedJavaScriptMessage(paths []string, importers map[string][]string) string {
	sorted := append([]string{}, paths...)
	sort.Strings(sorted)
	count := len(sorted)
	headline := fmt.Sprintf("%d JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them.", count)
	if count == 1 {
		headline = "1 JavaScript file is part of this project and Coach analyses TypeScript only, so rules did not read it."
	}
	return headline + " " + namedFilesSentence(sorted, importers) + " " + domain.ListedJavaScriptLimit
}

func namedFilesSentence(sorted []string, importers map[string][]string) string {
	shown := sorted
	if len(shown) > namedJavaScriptFiles {
		shown = shown[:namedJavaScriptFiles]
	}
	named := make([]string, len(shown))
	for i, path := range shown {
		named[i] = path + importedBySuffix(importers[path])
	}
	sentence := "Files: " + strings.Join(named, ", ")
	if more := len(sorted) - len(shown); more > 0 {
		sentence += fmt.Sprintf(" and %d more", more)
	}
	return sentence + "."
}
