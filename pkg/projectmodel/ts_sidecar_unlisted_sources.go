package projectmodel

import (
	"fmt"
	"strings"
)

// A tsconfig lists the files its include reaches, and a scan analyses only those. The roots are named only when some
// tsconfig was opened: with none, every source is unlisted and `ts_no_project_config` already says so (#1019). TypeScript the include leaves out
// is analysed by no project, and nothing else says so, so these diagnostics do, and the model is incomplete. The limit
// that only one tsconfig covers a root's files is #628's.

// rootSourcesUnlistedDiagnostics names each root with first-party TypeScript sources that no tsconfig read in the scan
// lists. Each is a source coach skipped under a declared root, so the model that carries one is incomplete (#1065, the
// owner's ruling on #1031 row 3). A project lists a file of a root wherever its tsconfig is: a nested root, or a sibling
// that a tsconfig outside it includes, is listed, and only the files it leaves out are named.
func rootSourcesUnlistedDiagnostics(scopes []RootScope, testOnly func(path string) bool) []Diagnostic {
	var diagnostics []Diagnostic
	for _, scope := range scopes {
		if len(scope.UnlistedPaths) == 0 {
			continue
		}
		covered := scope.CandidateFiles > 0 || scope.ListedFiles > 0
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagRootSourcesUnlisted,
			Message: rootSourcesUnlistedMessage(scope.Root, scope.UnlistedPaths, covered, anyMatches(scope.UnlistedPaths, testOnly)),
			Path:    scope.Root,
		})
	}
	return diagnostics
}

func rootSourcesUnlistedMessage(root string, paths []string, covered, hasTests bool) string {
	subject, verb, pronoun := sourcesPhrase(len(paths))
	consequence := fmt.Sprintf("so %s not analysed", verb)
	remedy := "widen the include of the tsconfig.json that covers the root, or remove " + pronoun + " from its exclude" + scopeRemedy(hasTests)
	if !covered {
		consequence = fmt.Sprintf("so %s not analysed and the root's findings are missing", verb)
		remedy = "add a tsconfig.json under the root that includes " + pronoun + scopeRemedy(hasTests)
	}
	return fmt.Sprintf("root %q: %s listed by no tsconfig.json read in this scan (%s), %s; %s (analysing several tsconfigs is a documented limit, #628)", root, subject, namedPaths(paths), consequence, remedy)
}

// scopeRemedy is the clause that offers the default scope as a way to stop counting test files, said only when an
// unlisted file is one. It is reached only under --scope all: under production a test file is not counted at all.
func scopeRemedy(hasTests bool) string {
	if !hasTests {
		return ""
	}
	return ", or scan with --scope production, which leaves test files out"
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
func sourcesPhrase(count int) (subject, verb, pronoun string) {
	if count == 1 {
		return "1 TypeScript source file is", "it was", "it"
	}
	return fmt.Sprintf("%d TypeScript source files are", count), "they were", "them"
}
