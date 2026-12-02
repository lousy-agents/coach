package projectmodel

// keepImportEdges keeps the edges a file in scope writes, whatever they import: the scope decides which files the rules judge,
// and a production file that imports a test-classified file of a forbidden layer is still a violation.
func keepImportEdges(edges []ImportEdge, scope scopeFilter) []ImportEdge {
	return keepWhere(edges, func(edge ImportEdge) bool {
		return scope.inScopeNode(edge.From) && scope.inScopeSite(edge.Site)
	})
}

// keepCallFacts and keepReachabilityFacts decide by the file that acts, as keepImportEdges does: a call made in a file in scope,
// and a route whose source is in scope, stay whatever file they pass through or reach.
func keepCallFacts(calls []CallFact, scope scopeFilter) []CallFact {
	return keepWhere(calls, func(call CallFact) bool { return scope.inScopeNode(call.From) })
}

func keepReachabilityFacts(facts []ReachabilityFact, scope scopeFilter) []ReachabilityFact {
	return keepWhere(facts, func(fact ReachabilityFact) bool { return scope.inScopeNode(fact.Source) })
}
