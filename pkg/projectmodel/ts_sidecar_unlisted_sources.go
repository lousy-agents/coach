package projectmodel

import (
	"fmt"
	"path"
	"strings"
)

// A tsconfig lists the files its include reaches, and a scan analyses only those. The roots are named only when some
// tsconfig was opened: with none, every source is unlisted and `ts_no_project_config` already says so (#1019). TypeScript the
// include leaves out is analysed by no project, and nothing else says so, so these diagnostics do, and the model is
// incomplete. A config is read only when it is a tsconfig.json under a root, or one of those references it (#628).

// rootSourcesUnlistedDiagnostics names each root with first-party TypeScript sources that no tsconfig read in the scan
// lists. Each is a source coach skipped under a declared root, so the model that carries one is incomplete (#1065, the
// owner's ruling on #1031 row 3). A project lists a file of a root wherever its tsconfig is: a nested root, or a sibling
// that a tsconfig outside it includes, is listed, and only the files it leaves out are named.
func rootSourcesUnlistedDiagnostics(scopes []RootScope, testOnly func(path string) bool, configTexts map[string][]byte) []Diagnostic {
	var diagnostics []Diagnostic
	for _, scope := range scopes {
		if len(scope.UnlistedPaths) == 0 {
			continue
		}
		covered := scope.CandidateFiles > 0 || scope.ListedFiles > 0
		build := buildConfigFor(path.Join(scope.Root, "tsconfig.json"), scope.UnlistedPaths, configTexts)
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagRootSourcesUnlisted,
			Message: rootSourcesUnlistedMessage(scope.Root, scope.UnlistedPaths, covered, anyMatches(scope.UnlistedPaths, testOnly), build),
			Path:    scope.Root,
		})
	}
	return diagnostics
}

func anyMatches(paths []string, matches func(path string) bool) bool {
	if matches == nil {
		return false
	}
	for _, p := range paths {
		if matches(p) {
			return true
		}
	}
	return false
}

// maxNamedPaths bounds the files a cause names, so a root with hundreds of unlisted files stays one readable line.
const maxNamedPaths = 3

// namedPaths is the first few paths, in order, and how many more there are.
func namedPaths(paths []string) string {
	if len(paths) <= maxNamedPaths {
		return strings.Join(paths, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(paths[:maxNamedPaths], ", "), len(paths)-maxNamedPaths)
}

// sourcesPhrase is the count of unlisted sources with the verb and the pronoun that agree with it.
func sourcesPhrase(count int) (subject, was, object string) {
	if count == 1 {
		return "1 TypeScript file", "was", "it"
	}
	return fmt.Sprintf("%d TypeScript files", count), "were", "them"
}
