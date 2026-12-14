package projectmodel

import "golang.org/x/tools/go/ssa"

// PassedFunctionValue is a call that hands function values to a callee declared outside the analysed packages. The
// callee has no body the walk reads, so it may run them, and the call graph has no edge to them.
type PassedFunctionValue struct {
	Path    string
	Targets []string
}

// passedFunctionValues returns the functions that site hands to a statically known callee outside the roots, and false
// when it hands none or the callee is in the roots. A callee in the roots is walked, and its own call through the
// parameter is a bound of its own; an interface call or a call through a function value has no static callee to judge.
func passedFunctionValues(site ssa.CallInstruction, localPkgPaths map[string]bool, callees *calleeResolver) ([]*ssa.Function, bool) {
	common := site.Common()
	callee := common.StaticCallee()
	if callee == nil || !declaredOutside(callees.staticCall(callee), localPkgPaths) {
		return nil, false
	}
	var passed []*ssa.Function
	seen := map[ssa.Value]bool{}
	for _, arg := range common.Args {
		passed = appendFunctionValues(passed, arg, seen)
	}
	return passed, len(passed) > 0
}

// appendFunctionValues adds the functions value stands for: a function, a closure over one, or a local variable that
// holds either on some path, which SSA joins in a phi.
func appendFunctionValues(passed []*ssa.Function, value ssa.Value, seen map[ssa.Value]bool) []*ssa.Function {
	if seen[value] {
		return passed
	}
	seen[value] = true
	switch value := value.(type) {
	case *ssa.Function:
		return append(passed, value)
	case *ssa.MakeClosure:
		if fn, ok := value.Fn.(*ssa.Function); ok {
			return append(passed, fn)
		}
	case *ssa.Phi:
		for _, edge := range value.Edges {
			passed = appendFunctionValues(passed, edge, seen)
		}
	}
	return passed
}

// declaredOutside is whether every function the callee stands for is outside the roots. A callee that stands for none
// is taken to be in them, so a call is never guessed to leave them.
func declaredOutside(resolved resolvedCallees, localPkgPaths map[string]bool) bool {
	if len(resolved.targets) == 0 {
		return false
	}
	for _, target := range resolved.targets {
		if localPkgPaths[writtenPackagePath(target)] {
			return false
		}
	}
	return true
}

// passedTargets are the declared functions a passed function value stands for: a bound method value or a method
// expression stands for its method, as in a call.
func passedTargets(passed []*ssa.Function, callees *calleeResolver) []string {
	var targets []string
	for _, fn := range passed {
		for _, target := range callees.staticCall(fn).targets {
			targets = append(targets, graphNodeID(target))
		}
	}
	return targets
}
