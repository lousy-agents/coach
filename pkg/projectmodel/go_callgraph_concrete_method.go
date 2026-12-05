package projectmodel

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// concreteMethod is the function of a concrete method. A method of an instantiated generic type is found through its
// receiver's method set, so it is that instantiation's function, which has a body, and not the generic method's.
func (r *calleeResolver) concreteMethod(method *types.Func) *ssa.Function {
	if method == method.Origin() {
		return r.prog.FuncValue(method)
	}
	selection := r.prog.MethodSets.MethodSet(method.Signature().Recv().Type()).Lookup(method.Pkg(), method.Name())
	if selection == nil {
		return nil
	}
	return r.prog.MethodValue(selection)
}
