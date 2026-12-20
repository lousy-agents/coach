package doctor_test

import (
	"go/ast"
	"go/token"
	"strings"
)

// madeSentinels are the package variables named Err that file initialises with errors.New.
func madeSentinels(file *ast.File) []string {
	var names []string
	for _, decl := range file.Decls {
		names = append(names, declSentinels(decl)...)
	}
	return names
}

func declSentinels(decl ast.Decl) []string {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.VAR {
		return nil
	}
	var names []string
	for _, spec := range gen.Specs {
		names = append(names, specSentinels(spec.(*ast.ValueSpec))...)
	}
	return names
}

func specSentinels(spec *ast.ValueSpec) []string {
	var names []string
	for i, name := range spec.Names {
		if strings.HasPrefix(name.Name, "Err") && i < len(spec.Values) && isErrorsNew(spec.Values[i]) {
			names = append(names, name.Name)
		}
	}
	return names
}

func isErrorsNew(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := selector.X.(*ast.Ident)
	return ok && pkg.Name == "errors" && selector.Sel.Name == "New"
}
