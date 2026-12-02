package projectmodel

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// literalArgumentFacts treats a function literal written in the roots and passed to a function outside them as called
// where it is passed, whether or not that code ever calls it: the code that calls it is not walked, so without this
// edge a handler that hands a literal to errgroup.Go, sync.Once.Do or a transaction wrapper reaches nothing through it
// (#1232). It errs toward showing a real database call in a handler, at the cost of a finding on a literal that is
// stored and never run. A named function or method value passed outside is not followed (#1239), a literal passed to a
// function in the roots is reached through the calls that function makes, and a literal that is itself a route handler
// is a source of its own, so the handler that registers it is not credited with its calls.
func literalArgumentFacts(caller *ssa.Function, common *ssa.CallCommon, localPkgPaths map[string]bool, handlerSig *types.Signature) []CallFact {
	callee := common.StaticCallee()
	if callee == nil || !outsideRoots(callee, localPkgPaths) {
		return nil
	}
	var facts []CallFact
	for _, arg := range common.Args {
		if literal := functionLiteral(arg); literal != nil && !isRouteHandler(literal, handlerSig) {
			facts = append(facts, CallFact{From: graphNodeID(caller), To: graphNodeID(literal)})
		}
	}
	return facts
}

// outsideRoots is whether callee was written outside the roots. A synthetic wrapper, the thunk of a method expression
// or the wrapper of a bound method value, is written in no package, so it is judged by the method it wraps; one whose
// method cannot be named is taken to be in the roots, so this rule never follows a literal on a guess.
func outsideRoots(callee *ssa.Function, localPkgPaths map[string]bool) bool {
	path := writtenPackagePath(callee)
	if path == "" {
		method, ok := callee.Object().(*types.Func)
		if !ok || method.Pkg() == nil {
			return false
		}
		path = method.Pkg().Path()
	}
	return !localPkgPaths[path]
}

func isRouteHandler(fn *ssa.Function, handlerSig *types.Signature) bool {
	return types.Identical(fn.Signature, handlerSig)
}

// functionLiteral is the anonymous function value holds, with or without the variables it captures, or nil.
func functionLiteral(value ssa.Value) *ssa.Function {
	if closure, ok := value.(*ssa.MakeClosure); ok {
		value = closure.Fn
	}
	if fn, ok := value.(*ssa.Function); ok && fn.Parent() != nil {
		return fn
	}
	return nil
}
