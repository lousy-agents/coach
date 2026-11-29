package projectmodel

import (
	"fmt"
	"path"
	"sort"

	"github.com/lousy-agents/coach/pkg/domain"
)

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
	var lists [][]string
	for _, scope := range scopes {
		if inPolicy[path.Clean(scope.Root)] {
			lists = append(lists, scope.UnlistedPaths)
		}
	}
	return sortedUnique(lists)
}

func sortedUnique(lists [][]string) []string {
	unique := map[string]bool{}
	for _, list := range lists {
		for _, p := range list {
			unique[p] = true
		}
	}
	paths := make([]string, 0, len(unique))
	for p := range unique {
		paths = append(paths, p)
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
