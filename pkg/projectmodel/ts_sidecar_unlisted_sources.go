package projectmodel

import (
	"fmt"
	"path"
	"sort"

	"github.com/lousy-agents/coach/pkg/domain"
)

// A tsconfig lists the files its include reaches, and a scan analyses only those. TypeScript the include leaves out
// is analysed by no project, and nothing else says so, so a reader of `complete: true` would take it as read. The
// limit that only one tsconfig covers a root's files is #628's.

// rootSourcesUnlistedDiagnostics names each root with TypeScript sources that no tsconfig read in the scan lists, and
// says whether the model is incomplete because of one. A root that no project lists a file of is incomplete: none of
// its findings can be there. A root with a project that lists some of it keeps `complete` as it was, until the owner
// rules on what `complete` promises where a policy's roots and a tsconfig disagree (#1031).
func rootSourcesUnlistedDiagnostics(scopes []RootScope) (diagnostics []Diagnostic, incomplete bool) {
	for _, scope := range scopes {
		if len(scope.UnlistedPaths) == 0 {
			continue
		}
		covered := scope.CandidateFiles > 0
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
	remedy := "widen the include of the tsconfig.json that covers the root"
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

// LayerSourceGapDiagnostics names each policy layer that contains TypeScript sources no tsconfig read in the scan
// lists, with the count of them: the layer rules did not read those files. A file is counted once, however many roots
// hold it and however many of the layer's prefixes contain it. Only the policy's roots are read.
func LayerSourceGapDiagnostics(model Model, policy ProjectScopePolicy) []Diagnostic {
	unlisted := unlistedPathsUnderRoots(model.RootScopes, policy.Roots)
	var diagnostics []Diagnostic
	for _, layer := range policy.Layers {
		count := countContainedBy(layer, unlisted)
		if count == 0 {
			continue
		}
		subject, _, pronoun := sourcesPhrase(count)
		diagnostics = append(diagnostics, Diagnostic{
			Code: DiagLayerSourcesUnlisted,
			Message: fmt.Sprintf("layer %q: %s listed by no tsconfig.json read in this scan, so the layer rules did not read %s; widen the include of the tsconfig.json that covers the layer's files (analysing several tsconfigs is a documented limit, #628)",
				layer.Name, subject, pronoun),
		})
	}
	return diagnostics
}

func unlistedPathsUnderRoots(scopes []RootScope, roots []string) []string {
	inPolicy := make(map[string]bool, len(roots))
	for _, root := range roots {
		inPolicy[path.Clean(root)] = true
	}
	seen := map[string]bool{}
	var paths []string
	for _, scope := range scopes {
		if !inPolicy[path.Clean(scope.Root)] {
			continue
		}
		for _, p := range scope.UnlistedPaths {
			if !seen[p] {
				seen[p] = true
				paths = append(paths, p)
			}
		}
	}
	sort.Strings(paths)
	return paths
}

func countContainedBy(layer ProjectScopePolicyLayer, paths []string) int {
	count := 0
	for _, p := range paths {
		if layerContainsPath(layer, p) {
			count++
		}
	}
	return count
}

func layerContainsPath(layer ProjectScopePolicyLayer, p string) bool {
	for _, prefix := range layer.Prefixes {
		if domain.LayerPrefixContains(prefix, p) {
			return true
		}
	}
	return false
}
