package projectmodel

func keepFiles(files []File, scope scopeFilter) []File {
	return keepWhere(files, func(file File) bool { return scope.inScopePath(file.Path) })
}

func keepPackageFiles(packages []Package, scope scopeFilter) []Package {
	if len(packages) == 0 {
		return packages
	}
	out := make([]Package, len(packages))
	for i, pkg := range packages {
		out[i] = pkg
		out[i].Files = keptPaths(pkg.Files, scope)
	}
	return out
}

// keepRootScopeFiles takes the test-only files out of each root's path lists and out of its counts, so a root that
// analyzed every candidate still does, and the layer membership counts only what is in scope.
func keepRootScopeFiles(scopes []RootScope, scope scopeFilter) []RootScope {
	if len(scopes) == 0 {
		return scopes
	}
	out := make([]RootScope, len(scopes))
	for i, rootScope := range scopes {
		out[i] = keepRootFiles(rootScope, scope)
	}
	return out
}

func keepRootFiles(root RootScope, scope scopeFilter) RootScope {
	analyzed := keptPaths(root.AnalyzedPaths, scope)
	unanalyzed := keptPaths(root.UnanalyzedPaths, scope)
	droppedAnalyzed := len(root.AnalyzedPaths) - len(analyzed)
	droppedUnanalyzed := len(root.UnanalyzedPaths) - len(unanalyzed)

	root.AnalyzedPaths = analyzed
	root.UnanalyzedPaths = unanalyzed
	root.UnlistedPaths = keptPaths(root.UnlistedPaths, scope)
	root.AnalyzedFiles -= droppedAnalyzed
	root.CandidateFiles -= droppedAnalyzed + droppedUnanalyzed
	return root
}

func keptPaths(paths []string, scope scopeFilter) []string {
	return keepWhere(paths, scope.inScopePath)
}

// keepWhere returns the items keep accepts. A slice that came in non-nil leaves non-nil, so a model that listed nothing
// in scope still differs from one that listed nothing at all.
func keepWhere[T any](items []T, keep func(T) bool) []T {
	var kept []T
	for _, item := range items {
		if keep(item) {
			kept = append(kept, item)
		}
	}
	if items != nil && kept == nil {
		return []T{}
	}
	return kept
}
