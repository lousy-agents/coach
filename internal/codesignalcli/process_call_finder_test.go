package codesignalcli

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"testing"
)

type processCall struct {
	callee string
	call   *ast.CallExpr
	inside *ast.FuncDecl
}

func processCallsOfSource(t *testing.T, name string, source []byte) []processCall {
	t.Helper()
	parsed, err := parser.ParseFile(token.NewFileSet(), name, source, 0)
	if err != nil {
		t.Fatal(err)
	}
	var found []processCall
	for _, declaration := range parsed.Decls {
		found = append(found, callsInDeclaration(declaration)...)
	}
	return found
}

func callsInDeclaration(declaration ast.Decl) []processCall {
	function, isFunction := declaration.(*ast.FuncDecl)
	if !isFunction || function.Body == nil {
		return nil
	}
	return callsInFunction(function)
}

func callsInFunction(function *ast.FuncDecl) []processCall {
	var found []processCall
	ast.Inspect(function.Body, func(node ast.Node) bool {
		call, isCall := node.(*ast.CallExpr)
		if !isCall {
			return true
		}
		if callee := processCallee(call); callee != "" {
			found = append(found, processCall{callee: callee, call: call, inside: function})
		}
		return true
	})
	return found
}

func processCallee(call *ast.CallExpr) string {
	selector, isSelector := call.Fun.(*ast.SelectorExpr)
	if !isSelector {
		return ""
	}
	pkg, isIdent := selector.X.(*ast.Ident)
	if !isIdent {
		return ""
	}
	switch name := pkg.Name + "." + selector.Sel.Name; name {
	case "exec.Command", "exec.CommandContext", "subprocess.Probe", "subprocess.ProbeAt":
		return name
	}
	return ""
}

func processCallsIn(t *testing.T, path string) []processCall {
	t.Helper()
	source, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return processCallsOfSource(t, path, source)
}
