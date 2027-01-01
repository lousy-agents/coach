package planted

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"

	"github.com/lousy-agents/coach/eval/internal/evalmanifest"
)

// lowerAlias is the name under which a planted file imports the package it calls, as the generator's packages do.
const lowerAlias = "lower"

// sitesOf lists the places of the problem in its file: the function that holds it and, when an import is the problem,
// the import and each call through it.
func sitesOf(path string, content []byte, symbol, wrongImport string) ([]evalmanifest.Site, error) {
	files := token.NewFileSet()
	parsed, err := parser.ParseFile(files, path, content, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("planted: %w", err)
	}
	site := func(kind evalmanifest.SiteKind, symbol string, node ast.Node) evalmanifest.Site {
		return evalmanifest.Site{Kind: kind, Path: path, Symbol: symbol, StartLine: files.Position(node.Pos()).Line, EndLine: files.Position(node.End()).Line}
	}
	sites := []evalmanifest.Site{}
	for _, declaration := range parsed.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && functionSymbol(function) == symbol {
			function.Doc = nil
			sites = append(sites, site(evalmanifest.FunctionSite, symbol, function))
		}
	}
	if wrongImport == "" {
		return sites, nil
	}
	for _, spec := range parsed.Imports {
		if spec.Path.Value == strconv.Quote(wrongImport) {
			sites = append(sites, site(evalmanifest.ImportSite, wrongImport, spec))
		}
	}
	for _, call := range callsThrough(parsed, lowerAlias) {
		sites = append(sites, site(evalmanifest.CallSite, lowerAlias+"."+call.Fun.(*ast.SelectorExpr).Sel.Name, call))
	}
	return sites, nil
}

func functionSymbol(function *ast.FuncDecl) string {
	if function.Recv == nil {
		return function.Name.Name
	}
	receiver := function.Recv.List[0].Type
	if pointer, ok := receiver.(*ast.StarExpr); ok {
		receiver = pointer.X
	}
	return receiver.(*ast.Ident).Name + "." + function.Name.Name
}

func callsThrough(file *ast.File, alias string) []*ast.CallExpr {
	calls := []*ast.CallExpr{}
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if selector, ok := call.Fun.(*ast.SelectorExpr); ok {
			if name, ok := selector.X.(*ast.Ident); ok && name.Name == alias {
				calls = append(calls, call)
			}
		}
		return true
	})
	return calls
}
