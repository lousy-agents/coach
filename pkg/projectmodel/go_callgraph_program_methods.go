package projectmodel

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// index collects every method of the loaded program by types.Func.Id: the methods ssautil.AllFunctions reaches,
// generic instantiations among them, and the method sets of every declared named type of every package.
func (x *implementationIndex) index() {
	if x.methodsByID != nil {
		return
	}
	x.methodsByID = map[string][]*ssa.Function{}
	for fn := range ssautil.AllFunctions(x.prog) {
		x.addMethodOf(fn)
	}
	for _, pkg := range x.prog.AllPackages() {
		x.addPackageTypes(pkg)
	}
}

func (x *implementationIndex) addPackageTypes(pkg *ssa.Package) {
	for _, member := range pkg.Members {
		if declared, ok := member.(*ssa.Type); ok {
			x.addMethodsOf(declared.Type())
		}
	}
}

// addMethodsOf adds the methods of a declared named type and of its pointer.
func (x *implementationIndex) addMethodsOf(declared types.Type) {
	x.addMethodSet(declared)
	x.addMethodSet(types.NewPointer(declared))
}

func (x *implementationIndex) addMethodSet(recv types.Type) {
	for selection := range x.prog.MethodSets.MethodSet(recv).Methods() {
		x.addMethod(x.prog.MethodValue(selection))
	}
}

// addMethodOf indexes the method fn names only when go/ssa builds a function for its receiver. MethodValue builds none
// for an interface, a generic type, or an instance whose type arguments hold a type parameter, which a generic body
// makes when it calls a method of its own type parameter's instantiation and which no value can hold at run time.
func (x *implementationIndex) addMethodOf(fn *ssa.Function) {
	method, ok := fn.Object().(*types.Func)
	if !ok || fn.Signature.Recv() == nil {
		return
	}
	if selection := x.prog.MethodSets.MethodSet(fn.Signature.Recv().Type()).Lookup(method.Pkg(), method.Name()); selection != nil {
		x.addMethod(x.prog.MethodValue(selection))
	}
}

func (x *implementationIndex) addMethod(fn *ssa.Function) {
	if fn == nil {
		return
	}
	if method, ok := fn.Object().(*types.Func); ok {
		x.methodsByID[method.Id()] = append(x.methodsByID[method.Id()], fn)
	}
}
