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

// importedBySuffix says which analysed files import a JavaScript file, so a reader who sees tailwind.config.js named knows
// the TypeScript file that brought it in. A file the program holds without a relative import to it has no importer to name.
func importedBySuffix(importers []string) string {
	if len(importers) == 0 {
		return ""
	}
	shown := importers
	if len(shown) > namedJavaScriptFiles {
		shown = shown[:namedJavaScriptFiles]
	}
	suffix := " (imported by " + strings.Join(shown, ", ")
	if more := len(importers) - len(shown); more > 0 {
		suffix += fmt.Sprintf(" and %d more", more)
	}
	return suffix + ")"
}

// importersOfKept keeps the importers of the JavaScript files that stayed in scope, so a file narrowed out names no importer.
func importersOfKept(importers map[string][]string, kept []string) map[string][]string {
	var narrowed map[string][]string
	for _, path := range kept {
		if reachedBy, ok := importers[path]; ok {
			if narrowed == nil {
				narrowed = map[string][]string{}
			}
			narrowed[path] = reachedBy
		}
	}
	return narrowed
}
