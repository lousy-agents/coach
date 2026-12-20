package doctor_test

import (
	"go/ast"
	"slices"
)

// decoderFormatters are the spec decoders' own helpers that write the values they are given into an error, as fmt's
// formatters do. Outside the decoders a call to one is held to the formatter rule, so host data cannot reach an error
// through them (review round 5, R5-M1).
var decoderFormatters = map[string]bool{"require": true, "eachUnmet": true, "requireUnique": true}

// decoderHelperCalls checks the calls to decoderFormatters in one declaration.
func decoderHelperCalls(decl ast.Decl, sentinels map[string]bool) []string {
	scope := declaredScope(decl, sentinels)
	var uses []string
	ast.Inspect(decl, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := calledName(call.Fun)
		if decoderFormatters[name] && slices.ContainsFunc(call.Args, func(arg ast.Expr) bool { return !scope.made(arg) }) {
			uses = append(uses, "passes "+name+" a value the library did not make")
		}
		return true
	})
	return uses
}

// calledName is the name of a function called directly, with or without type arguments.
func calledName(fun ast.Expr) string {
	switch callee := fun.(type) {
	case *ast.Ident:
		return callee.Name
	case *ast.IndexExpr:
		return calledName(callee.X)
	case *ast.IndexListExpr:
		return calledName(callee.X)
	}
	return ""
}
