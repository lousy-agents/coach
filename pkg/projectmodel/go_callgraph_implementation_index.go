package projectmodel

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// implementationIndex finds the implementations of an interface method by class hierarchy analysis, as
// golang.org/x/tools/go/callgraph/cha does it, over the functions ssautil.AllFunctions finds. Those hold the methods of
// exported types and of every type the program converts to an interface, generic instantiations included, so an
// unexported type no code converts -- which can never be the dynamic value -- stays out, while a converted type that
// never reaches a particular call still counts: a may-call edge, kept rather than dropping a route a running program
// takes.
type implementationIndex struct {
	prog        *ssa.Program
	methodsByID map[string][]*ssa.Function
}

// of returns the methods whose receiver implements the interface type receiver, for method. Methods are keyed by
// types.Func.Id, not name, so two unexported methods spelled alike in different packages stay apart.
func (x *implementationIndex) of(receiver types.Type, method *types.Func) []*ssa.Function {
	iface, ok := receiver.Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	x.index()
	var implementations []*ssa.Function
	for _, candidate := range x.methodsByID[method.Id()] {
		if types.Implements(candidate.Signature.Recv().Type(), iface) {
			implementations = append(implementations, candidate)
		}
	}
	return implementations
}

func (x *implementationIndex) index() {
	if x.methodsByID != nil {
		return
	}
	x.methodsByID = map[string][]*ssa.Function{}
	for fn := range ssautil.AllFunctions(x.prog) {
		if fn.Signature.Recv() == nil {
			continue
		}
		if method, ok := fn.Object().(*types.Func); ok {
			x.methodsByID[method.Id()] = append(x.methodsByID[method.Id()], fn)
		}
	}
}
