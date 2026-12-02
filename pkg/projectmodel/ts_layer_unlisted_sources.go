package projectmodel

import (
	"fmt"
	"path"
	"sort"
)

// LayerSourceGapDiagnostics names each policy layer that contains first-party TypeScript sources no tsconfig read in the
// scan lists, with the count of them and the first few paths (model.RootScopes already holds only the first-party ones): the layer rules did not read those files. A file is counted once, however many roots
// hold it and however many of the layer's prefixes contain it. Only the policy's roots are read. With no tsconfig opened
// every source is unlisted and `ts_no_project_config` has said so, so no layer is named.
func LayerSourceGapDiagnostics(model Model, policy ProjectScopePolicy, testOnly func(path string) bool) []Diagnostic {
	if !sourceResolverOpened(model.Coverage.Counts) {
		return nil
	}
	unlisted := unlistedPathsUnderRoots(model.RootScopes, policy.Roots)
	var diagnostics []Diagnostic
	for _, layer := range policy.Layers {
		contained := containedBy(layer, unlisted)
		if len(contained) == 0 {
			continue
		}
		subject, was, object := sourcesPhrase(len(contained))
		diagnostics = append(diagnostics, Diagnostic{
			Code: DiagLayerSourcesUnlisted,
			Message: fmt.Sprintf("layer %q: %s listed by no tsconfig.json read in this scan %s not analysed, so the layer rules did not read %s (%s). To analyse %s, add a tsconfig.json in a directory the build does not compile, in the directory that holds %s, whose include lists %s. %s %s The config for the layer's files is not named here, because no single config is known to cover %s; an edit to the build's include or exclude can change or break the build, so check first whether that config drives your build, and make such an edit only if no separate tsconfig.json can list %s.%s",
				layer.Name, subject, was, object, namedPaths(contained), object, object, object, commitFirst, buildConsequence, namedPaths(contained), object, scopeOptOut(anyMatches(contained, testOnly), object)),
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

func containedBy(layer ProjectScopePolicyLayer, paths []string) []string {
	var contained []string
	for _, p := range paths {
		if layerMatchesAnyPath(layer, []string{p}) {
			contained = append(contained, p)
		}
	}
	return contained
}
