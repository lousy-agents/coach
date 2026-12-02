package projectmodel

import (
	"fmt"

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
	}
	return narrowed
}

// listedJavaScriptDiagnostics is one cause per root that lists JavaScript, whatever the extensions. The message states
// the total, and Coverage.Counts the split.
func listedJavaScriptDiagnostics(scopes []RootScope) []Diagnostic {
	var diagnostics []Diagnostic
	for _, scope := range scopes {
		total := len(scope.ListedJavaScriptPaths) + len(scope.ImportedJavaScriptPaths)
		if total == 0 {
			continue
		}
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagSourcesListedNotAnalysed,
			Message: listedJavaScriptMessage(total, len(scope.ImportedJavaScriptPaths) > 0),
			Path:    scope.Root,
		})
	}
	return diagnostics
}

// listedJavaScriptMessage states the total of JavaScript files in the program under a root. A root that holds one that an import
// reached gets the remedy that takes files out of the program, because an include or exclude changes what the tsconfig
// lists and leaves an imported file in it.
func listedJavaScriptMessage(count int, anyImported bool) string {
	remedy := domain.ListedJavaScriptRemedy
	if anyImported {
		remedy = domain.ImportedJavaScriptRemedy
	}
	if count == 1 {
		return "1 JavaScript file is part of this project and Coach analyses TypeScript only, so rules did not read it. " + remedy
	}
	return fmt.Sprintf("%d JavaScript files are part of this project and Coach analyses TypeScript only, so rules did not read them. %s", count, remedy)
}
