package projectmodel

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

// implementationIndex finds the implementations of an interface method by class hierarchy analysis, as
// golang.org/x/tools/go/callgraph/cha does it, over every type in the loaded program: the methods of every named type of
// every package, standard library and dependencies included, and of every generic instantiation the program builds. A
// declared type counts even when the program never converts it to an interface, so a value the call never holds can make
// the dispatch a bound; it never makes it a witness. An instantiation of a generic type counts only once the program
// builds it, where it is converted to an interface or has a method called.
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
