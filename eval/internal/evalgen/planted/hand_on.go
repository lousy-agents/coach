package planted

import (
	"go/ast"
	"path"
	"slices"
	"strconv"
)

// leadsTo is true when the clean version may call the allowed package's function in place of the target's. The two
// behave alike, and the way does not pass a layer behind the required one before the required one itself.
func (in survey) leadsTo(from, allowed, target *goPackage, name string) bool {
	outer := in.policy.layerOf(from.dir)
	for _, pkg := range in.wayOf(allowed, target, name) {
		layer := in.policy.layerOf(pkg.dir)
		if layer >= 0 && layer == in.policy.required() || pkg == target && !in.policy.goesAround(outer, layer) {
			return true
		}
		if in.policy.goesAround(outer, layer) {
			return false
		}
	}
	return false
}

// wayOf lists the packages from the first to the target, both included, when each function on the way only returns what
// the next package's function of the same name returns for the same arguments. It is empty when there is no such way.
func (in survey) wayOf(from, target *goPackage, name string) []*goPackage {
	way := []*goPackage{}
	for from != target {
		if from == nil || slices.Contains(way, from) {
			return nil
		}
		way = append(way, from)
		from = in.nextHand(from, name)
	}
	return append(way, target)
}

func (in survey) nextHand(pkg *goPackage, name string) *goPackage {
	for _, file := range pkg.files {
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if ok && function.Recv == nil && function.Name.Name == name {
				return in.packages[in.importedAs(file, forwardedThrough(function))]
			}
		}
	}
	return nil
}

// forwardedThrough is the package name in a function that is only "return name.Same(its own parameters)", or empty.
func forwardedThrough(function *ast.FuncDecl) string {
	if function.Body == nil || len(function.Body.List) != 1 {
		return ""
	}
	returned, ok := function.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(returned.Results) != 1 {
		return ""
	}
	call, ok := returned.Results[0].(*ast.CallExpr)
	if !ok || !passesParameters(function, call) {
		return ""
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != function.Name.Name {
		return ""
	}
	through, _ := selector.X.(*ast.Ident)
	if through == nil {
		return ""
	}
	return through.Name
}

func passesParameters(function *ast.FuncDecl, call *ast.CallExpr) bool {
	names := []string{}
	for _, field := range function.Type.Params.List {
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
	}
	if len(names) != len(call.Args) {
		return false
	}
	for index, argument := range call.Args {
		if passed, ok := argument.(*ast.Ident); !ok || passed.Name != names[index] {
			return false
		}
	}
	return true
}

func (in survey) importedAs(file *ast.File, name string) string {
	for _, spec := range file.Imports {
		dir, ours := in.dirOf(spec)
		if !ours {
			continue
		}
		written, _ := strconv.Unquote(spec.Path.Value)
		called := path.Base(written)
		if pkg := in.packages[dir]; pkg != nil && pkg.name != "" {
			called = pkg.name
		}
		if spec.Name != nil {
			called = spec.Name.Name
		}
		if called == name {
			return dir
		}
	}
	return ""
}
