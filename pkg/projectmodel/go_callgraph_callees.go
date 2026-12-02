package projectmodel

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// calleeResolver maps a call to the declared functions it may reach. A
// compiler-generated wrapper stands for the function it wraps, and an
// interface method stands for every implementation found by class hierarchy
// analysis, as golang.org/x/tools/go/callgraph/cha does it, over the
// functions ssautil.AllFunctions finds. Those hold the methods of exported
// types and of every type the program converts to an interface, so an
// unexported type no code converts -- which can never be the dynamic value --
// stays out, while a converted type that never reaches this particular call
// still counts: a may-call edge, kept rather than dropping a route a running
// program takes.
type calleeResolver struct {
	prog        *ssa.Program
	methodsByID map[string][]*ssa.Function
}

// resolvedCallees is what one call reaches: the declared functions, and the
// compiler-generated wrappers whose target method has no function to follow.
type resolvedCallees struct {
	targets    []*ssa.Function
	unresolved []string
}

func newCalleeResolver(prog *ssa.Program) *calleeResolver {
	return &calleeResolver{prog: prog}
}

func (r *calleeResolver) staticCall(callee *ssa.Function) resolvedCallees {
	var out resolvedCallees
	r.resolve(callee, &out, map[*ssa.Function]bool{})
	return out
}

func (r *calleeResolver) interfaceCall(call *ssa.CallCommon) resolvedCallees {
	var out resolvedCallees
	r.dispatch(call.Value.Type(), call.Method, &out, map[*ssa.Function]bool{})
	return out
}

// resolve adds what fn stands for. A compiler-generated function (fn.Pkg ==
// nil) -- a generic instantiation, a bound method value, a method-expression
// thunk, or a promoted-method wrapper -- stands for the function go/ssa
// records only as fn.Object(), taken at its generic origin because the
// program holds no function for an instantiation; an interface method there
// -- an interface method value, or a method promoted from an embedded
// interface -- stands for its implementations. seen stops the recursion
// through a type that embeds the interface it implements.
func (r *calleeResolver) resolve(fn *ssa.Function, out *resolvedCallees, seen map[*ssa.Function]bool) {
	if seen[fn] {
		return
	}
	seen[fn] = true
	if fn.Pkg != nil {
		out.add(fn)
		return
	}
	if method, ok := fn.Object().(*types.Func); ok {
		if target := r.prog.FuncValue(method.Origin()); target != nil {
			out.add(target)
			return
		}
		if recv := method.Signature().Recv(); recv != nil && types.IsInterface(recv.Type()) {
			r.dispatch(recv.Type(), method, out, seen)
			return
		}
	}
	out.unresolved = append(out.unresolved, fn.RelString(nil))
}

// dispatch adds the implementations of method on the interface type
// receiver. Methods are keyed by types.Func.Id, not name, so two unexported
// methods spelled alike in different packages stay apart.
func (r *calleeResolver) dispatch(receiver types.Type, method *types.Func, out *resolvedCallees, seen map[*ssa.Function]bool) {
	iface, ok := receiver.Underlying().(*types.Interface)
	if !ok {
		return
	}
	if r.methodsByID == nil {
		r.index()
	}
	for _, implementation := range r.methodsByID[method.Id()] {
		if types.Implements(implementation.Signature.Recv().Type(), iface) {
			r.resolve(implementation, out, seen)
		}
	}
}

func (r *calleeResolver) index() {
	r.methodsByID = map[string][]*ssa.Function{}
	for fn := range ssautil.AllFunctions(r.prog) {
		if fn.Signature.Recv() == nil {
			continue
		}
		if method, ok := fn.Object().(*types.Func); ok {
			r.methodsByID[method.Id()] = append(r.methodsByID[method.Id()], fn)
		}
	}
}

func (c *resolvedCallees) add(fn *ssa.Function) {
	for _, target := range c.targets {
		if target == fn {
			return
		}
	}
	c.targets = append(c.targets, fn)
}
