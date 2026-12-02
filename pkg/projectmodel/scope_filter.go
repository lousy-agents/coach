package projectmodel

import "strings"

// Under --scope production a test file is out of scope for the project rules as it is for the file-local ones (#1111, PRD
// 8.1): the model the rules read leaves out its files, the import edges it writes, the calls it makes, the routes it starts,
// and its share of each root's analyzed files. What a production file imports, calls or reaches stays, even when the target
// is a test file: the scope decides which files the rules judge. Coverage is not touched: what the model could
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
