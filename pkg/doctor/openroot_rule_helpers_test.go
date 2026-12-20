package doctor_test

import "go/ast"

// openRootViolations returns one line per os.OpenRoot call in an osfs file that is not in the package-level func
// Open with Open's dir as its argument, because any other root would not be the directory the caller named.
func openRootViolations(source goSource, localNames map[string]string) []string {
	var violations []string
	for _, decl := range source.file.Decls {
		inOpen := isPackageOpen(decl)
		for _, call := range openRootCalls(decl, localNames) {
			violations = append(violations, openRootViolation(source.rel, call, inOpen)...)
		}
	}
	return violations
}

func isPackageOpen(decl ast.Decl) bool {
	fn, ok := decl.(*ast.FuncDecl)
	return ok && fn.Recv == nil && fn.Name.Name == "Open"
}

func openRootCalls(decl ast.Decl, localNames map[string]string) []*ast.CallExpr {
	var calls []*ast.CallExpr
	ast.Inspect(decl, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && isOpenRoot(call, localNames) {
			calls = append(calls, call)
		}
		return true
	})
	return calls
}

func isOpenRoot(call *ast.CallExpr, localNames map[string]string) bool {
	selector, ok := call.Fun.(*ast.SelectorExpr)
	return ok && selector.Sel.Name == "OpenRoot" && selectorPackage(selector, localNames) == "os"
}

func openRootViolation(rel string, call *ast.CallExpr, inOpen bool) []string {
	if !inOpen {
		return []string{rel + " calls os.OpenRoot outside func Open"}
	}
	if arg, ok := call.Args[0].(*ast.Ident); len(call.Args) != 1 || !ok || arg.Name != "dir" {
		return []string{rel + " calls os.OpenRoot on something other than Open's dir"}
	}
	return nil
}
