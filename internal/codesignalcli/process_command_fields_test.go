package codesignalcli

import (
	"go/ast"
)

// startedCommand is the variable that the command is kept in, or "" when it is not kept.
func startedCommand(found processCall) string {
	var name string
	ast.Inspect(found.inside.Body, func(node ast.Node) bool {
		if variable := keptIn(node, found.call); variable != "" {
			name = variable
		}
		return name == ""
	})
	return name
}

// keptIn is the variable that the call is assigned to, when the node is that assignment.
func keptIn(node ast.Node, call *ast.CallExpr) string {
	assignment, isAssignment := node.(*ast.AssignStmt)
	if !isAssignment || len(assignment.Rhs) != 1 || assignment.Rhs[0] != call {
		return ""
	}
	if variable, isIdent := assignment.Lhs[0].(*ast.Ident); isIdent {
		return variable.Name
	}
	return ""
}

// assignedField is every value assigned to variable.field in the function.
func assignedField(function *ast.FuncDecl, variable, field string) []ast.Expr {
	var values []ast.Expr
	ast.Inspect(function.Body, func(node ast.Node) bool {
		if assignment, isAssignment := node.(*ast.AssignStmt); isAssignment {
			values = append(values, fieldValues(assignment, variable, field)...)
		}
		return true
	})
	return values
}

func fieldValues(assignment *ast.AssignStmt, variable, field string) []ast.Expr {
	if len(assignment.Lhs) != len(assignment.Rhs) {
		return nil
	}
	var values []ast.Expr
	for i, target := range assignment.Lhs {
		if isField(target, variable, field) {
			values = append(values, assignment.Rhs[i])
		}
	}
	return values
}

func isField(expression ast.Expr, variable, field string) bool {
	selector, isSelector := expression.(*ast.SelectorExpr)
	if !isSelector || selector.Sel.Name != field {
		return false
	}
	owner, isIdent := selector.X.(*ast.Ident)
	return isIdent && owner.Name == variable
}
