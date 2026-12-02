package codesignalcli

import (
	"fmt"
	"go/ast"
	"go/token"
)

func problemsOf(found processCall, file string) []string {
	where := fmt.Sprintf("%s: %s in %s", file, found.callee, found.inside.Name.Name)
	switch found.callee {
	case "subprocess.Probe":
		return []string{where + " runs a probe in the scan's directory and environment: use ProbeAt with a directory of its own"}
	case "subprocess.ProbeAt":
		return probeAtProblems(found, where)
	}
	return commandProblems(found, where)
}

func probeAtProblems(found processCall, where string) []string {
	arguments := found.call.Args
	if len(arguments) < 5 {
		return []string{where + " is called with too few arguments to say its directory and environment"}
	}
	var problems []string
	if isEmptyString(arguments[3], found.inside) {
		problems = append(problems, where+" has no working directory of its own")
	}
	if isNil(arguments[4]) {
		problems = append(problems, where+" has no environment of its own")
	}
	return problems
}

func commandProblems(found processCall, where string) []string {
	started := startedCommand(found)
	if started == "" {
		return []string{where + " is not kept in a variable, so its directory and environment are not set here"}
	}
	var problems []string
	if values := assignedField(found.inside, started, "Dir"); len(values) == 0 || anyEmptyString(values, found.inside) {
		problems = append(problems, where+" does not set its working directory to a directory of its own")
	}
	if values := assignedField(found.inside, started, "Env"); len(values) == 0 || anyNil(values) {
		problems = append(problems, where+" does not set its environment")
	}
	return problems
}

// startedCommand is the variable that the command is kept in, or "" when it is not kept.
func startedCommand(found processCall) string {
	var name string
	ast.Inspect(found.inside.Body, func(node ast.Node) bool {
		assignment, isAssignment := node.(*ast.AssignStmt)
		if !isAssignment || len(assignment.Rhs) != 1 || assignment.Rhs[0] != found.call {
			return true
		}
		if variable, isIdent := assignment.Lhs[0].(*ast.Ident); isIdent {
			name = variable.Name
		}
		return false
	})
	return name
}

// assignedField is every value assigned to variable.field in the function.
func assignedField(function *ast.FuncDecl, variable, field string) []ast.Expr {
	var values []ast.Expr
	ast.Inspect(function.Body, func(node ast.Node) bool {
		assignment, isAssignment := node.(*ast.AssignStmt)
		if !isAssignment || len(assignment.Lhs) != len(assignment.Rhs) {
			return true
		}
		for i, target := range assignment.Lhs {
			if isField(target, variable, field) {
				values = append(values, assignment.Rhs[i])
			}
		}
		return true
	})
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

func anyEmptyString(values []ast.Expr, function *ast.FuncDecl) bool {
	for _, value := range values {
		if isEmptyString(value, function) {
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
