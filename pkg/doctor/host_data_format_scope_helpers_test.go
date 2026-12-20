package doctor_test

import "go/ast"

// funcScope is what a formatter call's declaration says about its arguments: every name it declares itself, which a
// sentinel's name does not make one.
type funcScope struct {
	locals    map[string]bool
	sentinels map[string]bool
}

func declaredScope(decl ast.Decl, sentinels map[string]bool) funcScope {
	scope := funcScope{locals: map[string]bool{}, sentinels: sentinels}
	ast.Inspect(decl, func(n ast.Node) bool {
		for _, name := range declaredNames(n) {
			scope.locals[name] = true
		}
		return true
	})
	return scope
}

// declaredNames are the names a node declares inside a function: parameters, results and receivers, := assignments,
// and var and const specs.
func declaredNames(n ast.Node) []string {
	switch node := n.(type) {
	case *ast.Field:
		return identNames(node.Names)
	case *ast.AssignStmt:
		return definedNames(node)
	case *ast.ValueSpec:
		return identNames(node.Names)
	case *ast.RangeStmt:
		return rangeNames(node)
	}
	return nil
}

func (scope funcScope) made(arg ast.Expr) bool {
	switch value := arg.(type) {
	case *ast.BasicLit:
		return true
	case *ast.Ident:
		return scope.sentinels[value.Name] && !scope.locals[value.Name]
	}
	return false
}
