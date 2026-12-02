package projectmodel

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"golang.org/x/tools/go/ssa"
)

// A program built by loadGoSnapshot creates every package the snapshot
// imports, so no Go source reaches a wrapper whose target package is
// missing; this builds such a program by hand to pin the guard.
func TestCalleeResolverNamesAWrapperWhoseTargetPackageTheProgramNeverCreated(t *testing.T) {
	fset := token.NewFileSet()
	dependency := checkPackage(t, fset, "example.com/dep", "package dep\n\ntype T struct{}\n\nfunc (T) M() {}\n", nil)
	source := "package embedder\n\nimport \"example.com/dep\"\n\ntype S struct{ dep.T }\n"
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	file, err := parser.ParseFile(fset, "embedder.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	embedder := checkFiles(t, fset, "example.com/embedder", []*ast.File{file}, info, dependency)

	prog := ssa.NewProgram(fset, 0)
	prog.CreatePackage(embedder, []*ast.File{file}, info, false)
	selection := prog.MethodSets.MethodSet(embedder.Scope().Lookup("S").Type()).Lookup(nil, "M")
	wrapper := prog.MethodValue(selection)

	resolved := newCalleeResolver(prog).staticCall(wrapper)

	if len(resolved.targets) != 0 {
		t.Fatalf("a wrapper whose target package is missing resolved to %v", resolved.targets)
	}
	diagnostic := unresolvedWrapperDiagnostic(resolved.unresolved, "embedder.go:1")
	if diagnostic.Code != DiagCallUnresolvedSyntheticWrapper || !strings.Contains(diagnostic.Message, "(example.com/embedder.S).M") {
		t.Fatalf("the diagnostic does not name the wrapper: %+v", diagnostic)
	}
}

func checkPackage(t *testing.T, fset *token.FileSet, path, source string, imported *types.Package) *types.Package {
	t.Helper()
	file, err := parser.ParseFile(fset, path+".go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	return checkFiles(t, fset, path, []*ast.File{file}, nil, imported)
}

func checkFiles(t *testing.T, fset *token.FileSet, path string, files []*ast.File, info *types.Info, imported *types.Package) *types.Package {
	t.Helper()
	config := types.Config{Importer: importerOf{imported}}
	pkg, err := config.Check(path, fset, files, info)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

type importerOf struct{ pkg *types.Package }

func (i importerOf) Import(string) (*types.Package, error) { return i.pkg, nil }
