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
		x.addMethod(fn)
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

// addMethodsOf adds the methods of a declared non-generic, non-interface named type and of its pointer.
func (x *implementationIndex) addMethodsOf(declared types.Type) {
	named, ok := declared.(*types.Named)
	if !ok || named.TypeParams().Len() > 0 || types.IsInterface(named) {
		return
	}
	x.addMethodSet(named)
	x.addMethodSet(types.NewPointer(named))
}

func (x *implementationIndex) addMethodSet(recv types.Type) {
	for selection := range x.prog.MethodSets.MethodSet(recv).Methods() {
		x.addMethod(x.prog.MethodValue(selection))
	}
}

// addMethod indexes fn when it is a method with a function to follow: a generic method of an uninstantiated receiver
// is left out, since each instantiation the program builds is indexed instead.
func (x *implementationIndex) addMethod(fn *ssa.Function) {
	if fn == nil || fn.Signature.Recv() == nil || (fn.TypeParams().Len() > 0 && len(fn.TypeArgs()) == 0) {
		return
	}
	if method, ok := fn.Object().(*types.Func); ok {
		x.methodsByID[method.Id()] = append(x.methodsByID[method.Id()], fn)
	}
}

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
