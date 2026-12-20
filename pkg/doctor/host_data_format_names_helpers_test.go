package doctor_test

import "go/ast"

func rangeNames(loop *ast.RangeStmt) []string {
	var names []string
	for _, expr := range []ast.Expr{loop.Key, loop.Value} {
		if ident, ok := expr.(*ast.Ident); ok {
			names = append(names, ident.Name)
		}
	}
	return names
}

func definedNames(assign *ast.AssignStmt) []string {
	if assign.Tok.String() != ":=" {
		return nil
	}
	var names []string
	for _, expr := range assign.Lhs {
		if ident, ok := expr.(*ast.Ident); ok {
			names = append(names, ident.Name)
		}
	}
	return names
}

func identNames(idents []*ast.Ident) []string {
	names := make([]string, 0, len(idents))
	for _, ident := range idents {
		names = append(names, ident.Name)
	}
	return names
}
