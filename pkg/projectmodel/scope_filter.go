package projectmodel

import "strings"

// Under --scope production a test file is out of scope for the project rules as it is for the file-local ones (#1111, PRD
// 8.1): the model the rules read leaves out its files, the import edges it writes or receives, the calls and reachability
// facts that pass through it, and its share of each root's analyzed files. Coverage is not touched: what the model could
// not read was decided before, under the same classifier. Under --scope all, or with no classifier, the model is returned
// as it is.

// ModelInScope returns model without the test-only files that the scope leaves out. testOnly is the classifier for
// repository-relative paths; includesTests is --scope all. The returned model shares no slice with model that it changes.
func ModelInScope(model Model, testOnly func(path string) bool, includesTests bool) Model {
	if includesTests || testOnly == nil {
		return model
	}
	scope := scopeFilter{testOnly: testOnly}
	out := model
	out.Files = keepFiles(model.Files, scope)
	out.Packages = keepPackageFiles(model.Packages, scope)
	out.ImportEdges = keepImportEdges(model.ImportEdges, scope)
	out.CallFacts = keepCallFacts(model.CallFacts, scope)
	out.ReachabilityFacts = keepReachabilityFacts(model.ReachabilityFacts, scope)
	out.RootScopes = keepRootScopeFiles(model.RootScopes, scope)
	return out
}

type scopeFilter struct {
	testOnly func(path string) bool
}

func (s scopeFilter) inScopePath(path string) bool { return !s.testOnly(path) }

// inScopeNode is whether a graph node ID names a file the scope leaves out: "file:<path>" and "file:<path>#<name>" do, and
// any other ID (a package, a sink such as "(PrismaClient).findMany") names no file.
func (s scopeFilter) inScopeNode(nodeID string) bool {
	rest, ok := strings.CutPrefix(nodeID, "file:")
	if !ok {
		return true
	}
	filePath, _, _ := strings.Cut(rest, "#")
	return s.inScopePath(filePath)
}

// inScopeSite is whether the file of an import site ("<file>:<line>") is in scope. A Go edge runs between packages, so its
// site is the only file it names.
func (s scopeFilter) inScopeSite(site string) bool {
	if site == "" {
		return true
	}
	filePath := site
	if i := strings.LastIndex(site, ":"); i >= 0 {
		filePath = site[:i]
	}
	return s.inScopePath(filePath)
}

func keepFiles(files []File, scope scopeFilter) []File {
	var kept []File
	for _, file := range files {
		if scope.inScopePath(file.Path) {
			kept = append(kept, file)
		}
	}
	return kept
}

func keepPackageFiles(packages []Package, scope scopeFilter) []Package {
	if len(packages) == 0 {
		return packages
	}
	out := make([]Package, len(packages))
	for i, pkg := range packages {
		out[i] = pkg
		out[i].Files = nil
		for _, file := range pkg.Files {
			if scope.inScopePath(file) {
				out[i].Files = append(out[i].Files, file)
			}
		}
	}
	return out
}

func keepImportEdges(edges []ImportEdge, scope scopeFilter) []ImportEdge {
	var kept []ImportEdge
	for _, edge := range edges {
		if scope.inScopeNode(edge.From) && scope.inScopeNode(edge.To) && scope.inScopeSite(edge.Site) {
			kept = append(kept, edge)
		}
	}
	return kept
}

func keepCallFacts(calls []CallFact, scope scopeFilter) []CallFact {
	var kept []CallFact
	for _, call := range calls {
		if scope.inScopeNode(call.From) && scope.inScopeNode(call.To) {
			kept = append(kept, call)
		}
	}
	if calls != nil && kept == nil {
		return []CallFact{}
	}
	return kept
}

func keepReachabilityFacts(facts []ReachabilityFact, scope scopeFilter) []ReachabilityFact {
	var kept []ReachabilityFact
	for _, fact := range facts {
		if scope.reachabilityFactInScope(fact) {
			kept = append(kept, fact)
		}
	}
	if facts != nil && kept == nil {
		return []ReachabilityFact{}
	}
	return kept
}

func (s scopeFilter) reachabilityFactInScope(fact ReachabilityFact) bool {
	if !s.inScopeNode(fact.Source) || !s.inScopeNode(fact.Sink) {
		return false
	}
	for _, step := range fact.Path {
		if !s.inScopeNode(step.NodeID) {
			return false
		}
	}
	return true
}

// keepRootScopeFiles takes the test-only files out of each root's path lists and out of its counts, so a root that
// analyzed every candidate still does, and the layer membership counts only what is in scope.
func keepRootScopeFiles(scopes []RootScope, scope scopeFilter) []RootScope {
	if len(scopes) == 0 {
		return scopes
	}
	out := make([]RootScope, len(scopes))
	for i, rootScope := range scopes {
		out[i] = rootScope
		analyzed := keptPaths(rootScope.AnalyzedPaths, scope)
		unanalyzed := keptPaths(rootScope.UnanalyzedPaths, scope)
		out[i].AnalyzedPaths = analyzed
		out[i].UnanalyzedPaths = unanalyzed
		out[i].UnlistedPaths = keptPaths(rootScope.UnlistedPaths, scope)
		out[i].AnalyzedFiles = rootScope.AnalyzedFiles - (len(rootScope.AnalyzedPaths) - len(analyzed))
		out[i].CandidateFiles = rootScope.CandidateFiles - (len(rootScope.AnalyzedPaths) - len(analyzed)) - (len(rootScope.UnanalyzedPaths) - len(unanalyzed))
	}
	return out
}

func keptPaths(paths []string, scope scopeFilter) []string {
	var kept []string
	for _, p := range paths {
		if scope.inScopePath(p) {
			kept = append(kept, p)
		}
	}
	return kept
}
