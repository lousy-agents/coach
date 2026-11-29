package projectmodel

import "fmt"

// A tsconfig lists the files its include reaches, and a scan analyses only those. The roots are named only when some
// tsconfig was opened: with none, every source is unlisted and `ts_no_project_config` already says so (#1019). TypeScript the include leaves out
// is analysed by no project, and nothing else says so, so a reader of `complete: true` would take it as read. The
// limit that only one tsconfig covers a root's files is #628's.

// rootSourcesUnlistedDiagnostics names each root with TypeScript sources that no tsconfig read in the scan lists, and
// says whether the model is incomplete because of one. A root that no project lists a file of is incomplete: none of
// its findings can be there. A project lists a file of a root wherever its tsconfig is: a nested root, or a sibling
// that a tsconfig outside it includes, is listed. A root with a project that lists some of it keeps `complete` as it
// was, until the owner rules on what `complete` promises where a policy's roots and a tsconfig disagree (#1031).
func rootSourcesUnlistedDiagnostics(scopes []RootScope) (diagnostics []Diagnostic, incomplete bool) {
	for _, scope := range scopes {
		if len(scope.UnlistedPaths) == 0 {
			continue
		}
		covered := scope.CandidateFiles > 0 || scope.ListedFiles > 0
		diagnostics = append(diagnostics, Diagnostic{
			Code:    DiagRootSourcesUnlisted,
			Message: rootSourcesUnlistedMessage(scope.Root, len(scope.UnlistedPaths), covered),
			Path:    scope.Root,
		})
		incomplete = incomplete || !covered
	}
	return diagnostics, incomplete
}

func rootSourcesUnlistedMessage(root string, count int, covered bool) string {
	subject, verb, pronoun := sourcesPhrase(count)
	consequence := fmt.Sprintf("so %s not analysed", verb)
	remedy := "widen the include of the tsconfig.json that covers the root, or remove " + pronoun + " from its exclude"
	if !covered {
		consequence = fmt.Sprintf("so %s not analysed and the root's findings are missing", verb)
		remedy = "add a tsconfig.json under the root that includes " + pronoun
	}
	return fmt.Sprintf("root %q: %s listed by no tsconfig.json read in this scan, %s; %s (analysing several tsconfigs is a documented limit, #628)", root, subject, consequence, remedy)
}

// sourcesPhrase is the count of unlisted sources with the verb and the pronoun that agree with it.
func sourcesPhrase(count int) (subject, verb, pronoun string) {
	if count == 1 {
		return "1 TypeScript source file is", "it was", "it"
	}
	return fmt.Sprintf("%d TypeScript source files are", count), "they were", "them"
}
