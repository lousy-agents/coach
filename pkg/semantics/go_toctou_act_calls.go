package semantics

import (
	"github.com/lousy-agents/coach/pkg/semantics/internal/engine"
)

// goToctouActCallNames is the CWE-367 "act" call name set (Story 3): os
// calls whose target path can change between a preceding os.Stat/os.Lstat
// gate observing it and this call acting on it.
var goToctouActCallNames = map[string]bool{
	"Open":      true,
	"OpenFile":  true,
	"Remove":    true,
	"RemoveAll": true,
	"ReadFile":  true,
}

// findGoCallInSubtree searches n's subtree (including inside any nested
// statements/if -- this detector does no scope resolution, only syntactic
// call/argument-text matching) for the first call_expression accepted by
// match, or nil.
func findGoCallInSubtree(n engine.Node, match func(engine.Node) bool) engine.Node {
	if n == nil {
		return nil
	}
	if n.Kind() == "call_expression" && match(n) {
		return n
	}
	count := n.ChildCount()
	for i := 0; i < count; i++ {
		if found := findGoCallInSubtree(n.Child(i), match); found != nil {
			return found
		}
	}
	return nil
}

func goToctouActMatch(n engine.Node, source []byte, pathText string) bool {
	pkg, name, ok := goSelectorCallInfo(n, source)
	if !ok || pkg != "os" || !goToctouActCallNames[name] {
		return false
	}
	arg := goCallFirstArgument(n)
	return arg != nil && arg.Utf8Text(source) == pathText
}
