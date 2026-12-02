package codesignalcli

import (
	"go/ast"
	"go/token"
)

// isEmptyString is whether the expression is "" itself, or a variable that the function ever sets to "": a directory that may be
// empty is the scan's own.
func isEmptyString(expression ast.Expr, function *ast.FuncDecl) bool {
	if isEmptyLiteral(expression) {
		return true
	}
	variable, isIdent := expression.(*ast.Ident)
	return isIdent && setToEmptyString(function, variable.Name)
}

func isEmptyLiteral(expression ast.Expr) bool {
	literal, isLiteral := expression.(*ast.BasicLit)
	return isLiteral && literal.Kind == token.STRING && literal.Value == `""`
}

func setToEmptyString(function *ast.FuncDecl, name string) bool {
	var empty bool
	ast.Inspect(function.Body, func(node ast.Node) bool {
		assignment, isAssignment := node.(*ast.AssignStmt)
		if isAssignment && assignsEmptyTo(assignment, name) {
			empty = true
		}
		return !empty
	})
	return empty
}

func assignsEmptyTo(assignment *ast.AssignStmt, name string) bool {
	if len(assignment.Lhs) != len(assignment.Rhs) {
		return false
	}
	for i, target := range assignment.Lhs {
		if variable, isIdent := target.(*ast.Ident); isIdent && variable.Name == name && isEmptyLiteral(assignment.Rhs[i]) {
			return true
		}
	}
	return false
}

func anyNil(values []ast.Expr) bool {
	for _, value := range values {
		if isNil(value) {
			return true
		}
	}
	return false
}

func isNil(expression ast.Expr) bool {
	identifier, isIdent := expression.(*ast.Ident)
	return isIdent && identifier.Name == "nil"
}
func anyEmptyString(values []ast.Expr, function *ast.FuncDecl) bool {
	for _, value := range values {
		if isEmptyString(value, function) {
			return true
		}
	}
	return false
}
