package projectmodel

import "golang.org/x/tools/go/ssa"

// literalArgumentFacts treats a function literal written in the roots and passed to a function outside them as called
// where it is passed. The code that calls it is not walked, so without this edge a handler that hands a literal to
// errgroup.Go, sync.Once.Do or a transaction wrapper reaches nothing through it (#1232). A named function or method
// value passed outside is not followed, and a literal passed to a function in the roots is reached through the call
// that function makes.
func literalArgumentFacts(caller *ssa.Function, common *ssa.CallCommon, localPkgPaths map[string]bool) []CallFact {
	callee := common.StaticCallee()
	if callee == nil || localPkgPaths[writtenPackagePath(callee)] {
		return nil
	}
	var facts []CallFact
	for _, arg := range common.Args {
		if literal := functionLiteral(arg); literal != nil {
			facts = append(facts, CallFact{From: graphNodeID(caller), To: graphNodeID(literal)})
		}
	}
	return facts
}

// functionLiteral is the anonymous function value is, with or without the variables it captures, or nil.
func functionLiteral(value ssa.Value) *ssa.Function {
	if closure, ok := value.(*ssa.MakeClosure); ok {
		value = closure.Fn
	}
	if fn, ok := value.(*ssa.Function); ok && fn.Parent() != nil {
		return fn
	}
	return nil
}
