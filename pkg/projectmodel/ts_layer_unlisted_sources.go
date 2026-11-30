package projectmodel

import (
	"fmt"
	"path"
	"sort"
)

// LayerSourceGapDiagnostics names each policy layer that contains TypeScript sources no tsconfig read in the scan
// lists, with the count of them: the layer rules did not read those files. A file is counted once, however many roots
// hold it and however many of the layer's prefixes contain it. Only the policy's roots are read. With no tsconfig opened
// every source is unlisted and `ts_no_project_config` has said so, so no layer is named.
func LayerSourceGapDiagnostics(model Model, policy ProjectScopePolicy) []Diagnostic {
	if model.Coverage.Counts["tsconfig_count"] == 0 {
		return nil
	}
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
			Message: fmt.Sprintf("layer %q: %s listed by no tsconfig.json read in this scan, so the layer rules did not read %s; widen the include of the tsconfig.json that covers the layer's files, or remove %s from its exclude (analysing several tsconfigs is a documented limit, #628)",
				layer.Name, subject, pronoun, pronoun),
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
		if layerMatchesAnyPath(layer, []string{p}) {
			count++
		}
	}
	return count
}
