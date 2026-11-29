package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// namesBoundIn are the names a function binds itself (parameters, results, short and var declarations, range
// variables). A qualifier that one of them hides is a local variable, not the import it is named like.
func namesBoundIn(decl engine.Node, source []byte) map[string]bool {
	bound := parameterNames(decl.ChildByFieldName("parameters"), source)
	for name := range parameterNames(decl.ChildByFieldName("result"), source) {
		bound[name] = true
	}
	if body := decl.ChildByFieldName("body"); body != nil {
		for name := range identifiersDeclaredInSubtree(body, source) {
			bound[name] = true
		}
		for name := range rangeVariables(body, source) {
			bound[name] = true
		}
	}
	return bound
}

// rangeVariables are the names a range clause declares or assigns anywhere under n.
func rangeVariables(n engine.Node, source []byte) map[string]bool {
	names := map[string]bool{}
	if n.Kind() == "range_clause" {
		for name := range identifiersInNodeField(n, "left", source) {
			names[name] = true
		}
	}
	count := n.ChildCount()
	for i := 0; i < count; i++ {
		for name := range rangeVariables(n.Child(i), source) {
			names[name] = true
		}
	}
	return names
}
