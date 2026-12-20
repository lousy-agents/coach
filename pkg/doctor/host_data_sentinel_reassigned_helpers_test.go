package doctor_test

import (
	"go/ast"
	"go/token"
)

// reassignedNames are the names file assigns with "=" or an assignment operator, in parentheses or not, and the names
// whose address it takes, which lets it assign them through a pointer (review round 5, R5-M1).
func reassignedNames(file *ast.File) []string {
	var names []string
	ast.Inspect(file, func(n ast.Node) bool {
		names = append(names, assignedNames(n)...)
		names = append(names, addressedName(n)...)
		return true
	})
	return names
}

func assignedNames(n ast.Node) []string {
	assign, ok := n.(*ast.AssignStmt)
	if !ok || assign.Tok == token.DEFINE {
		return nil
	}
	var names []string
	for _, expr := range assign.Lhs {
		if ident, ok := ast.Unparen(expr).(*ast.Ident); ok {
			names = append(names, ident.Name)
		}
	}
	return names
}

func addressedName(n ast.Node) []string {
	unary, ok := n.(*ast.UnaryExpr)
	if !ok || unary.Op != token.AND {
		return nil
	}
	if ident, ok := ast.Unparen(unary.X).(*ast.Ident); ok {
		return []string{ident.Name}
	}
	return nil
}
