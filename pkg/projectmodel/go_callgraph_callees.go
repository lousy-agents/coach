package projectmodel

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// calleeResolver maps a call to the declared functions it may reach. A compiler-generated wrapper stands for the
// function it wraps, and an interface method stands for its implementation when implementationIndex finds exactly one.
// An interface method with several implementations is a bound of the search: following all of them would report a
// witness through a value the call may never hold, such as the store a decorator wraps.
type calleeResolver struct {
	prog            *ssa.Program
	implementations implementationIndex
}

// resolvedCallees is what one call reaches: the declared functions, the compiler-generated wrappers whose target method
// has no function to follow, and whether an interface dispatch on the way had several implementations and was not
// followed.
type resolvedCallees struct {
	targets    []*ssa.Function
	unresolved []string
	bounded    bool
}

func newCalleeResolver(prog *ssa.Program) *calleeResolver {
	return &calleeResolver{prog: prog, implementations: implementationIndex{prog: prog}}
}

func (r *calleeResolver) staticCall(callee *ssa.Function) resolvedCallees {
	walk := calleeWalk{resolver: r, seen: map[*ssa.Function]bool{}}
	walk.resolve(callee)
	return walk.result
}

func (r *calleeResolver) interfaceCall(call *ssa.CallCommon) resolvedCallees {
	walk := calleeWalk{resolver: r, seen: map[*ssa.Function]bool{}}
	walk.dispatch(call.Value.Type(), call.Method)
	return walk.result
}

// calleeWalk resolves one call. seen stops the recursion through a type that embeds the interface it implements.
type calleeWalk struct {
	resolver *calleeResolver
	seen     map[*ssa.Function]bool
	result   resolvedCallees
}

// resolve adds what fn stands for. A compiler-generated function (fn.Pkg == nil) -- a generic instantiation, a bound
// method value, a method-expression thunk, or a promoted-method wrapper -- stands for the function go/ssa records only
// as fn.Object(), taken at its generic origin; an interface method there -- an interface method value, or a method
// promoted from an embedded interface -- stands for its implementations.
func (w *calleeWalk) resolve(fn *ssa.Function) {
	if w.seen[fn] {
		return
	}
	w.seen[fn] = true
	if fn.Pkg != nil {
		w.add(fn)
		return
	}
	if method, ok := fn.Object().(*types.Func); ok {
		if target := w.resolver.prog.FuncValue(method.Origin()); target != nil {
			w.add(target)
			return
		}
		if receiver, ok := interfaceReceiver(method); ok {
			w.dispatch(receiver, method)
			return
		}
	}
	w.result.unresolved = append(w.result.unresolved, fn.RelString(nil))
}

func (w *calleeWalk) dispatch(receiver types.Type, method *types.Func) {
	implementations := calleeWalk{resolver: w.resolver, seen: w.seen}
	for _, implementation := range w.resolver.implementations.of(receiver, method) {
		implementations.resolve(implementation)
	}
	w.result.unresolved = append(w.result.unresolved, implementations.result.unresolved...)
	if implementations.result.bounded || len(implementations.result.targets) > 1 {
		w.result.bounded = true
		return
	}
	for _, target := range implementations.result.targets {
		w.add(target)
	}
}

func (w *calleeWalk) add(fn *ssa.Function) {
	for _, target := range w.result.targets {
		if target == fn {
			return
		}
	}
	w.result.targets = append(w.result.targets, fn)
}

// interfaceReceiver is the interface type method is declared on, when it is an interface method.
func interfaceReceiver(method *types.Func) (types.Type, bool) {
	recv := method.Signature().Recv()
	if recv == nil || !types.IsInterface(recv.Type()) {
		return nil, false
	}
	return recv.Type(), true
}
