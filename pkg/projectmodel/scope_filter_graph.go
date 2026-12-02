package projectmodel

func keepImportEdges(edges []ImportEdge, scope scopeFilter) []ImportEdge {
	return keepWhere(edges, func(edge ImportEdge) bool {
		return scope.inScopeNode(edge.From) && scope.inScopeNode(edge.To) && scope.inScopeSite(edge.Site)
	})
}

func keepCallFacts(calls []CallFact, scope scopeFilter) []CallFact {
	return keepWhere(calls, func(call CallFact) bool {
		return scope.inScopeNode(call.From) && scope.inScopeNode(call.To)
	})
}

func keepReachabilityFacts(facts []ReachabilityFact, scope scopeFilter) []ReachabilityFact {
	return keepWhere(facts, scope.reachabilityFactInScope)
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
