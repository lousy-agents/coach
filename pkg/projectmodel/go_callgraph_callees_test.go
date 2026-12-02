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
	depFile, err := parser.ParseFile(fset, "dep.go", "package dep\n\ntype T struct{}\n\nfunc (T) M() {}\n", 0)
	requireNoError(t, err)
	dependency, err := (&types.Config{}).Check("example.com/dep", fset, []*ast.File{depFile}, nil)
	requireNoError(t, err)
	file, err := parser.ParseFile(fset, "embedder.go", "package embedder\n\nimport \"example.com/dep\"\n\ntype S struct{ dep.T }\n", 0)
	requireNoError(t, err)
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	embedder, err := (&types.Config{Importer: importerOf{dependency}}).Check("example.com/embedder", fset, []*ast.File{file}, info)
	requireNoError(t, err)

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

func requireNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type importerOf struct{ pkg *types.Package }

func (i importerOf) Import(string) (*types.Package, error) { return i.pkg, nil }

func TestClassifyResolvedNamesTheWrappersWhenACallReachesNothingElse(t *testing.T) {
	result := classifyResolved("from", resolvedCallees{unresolved: []string{"(example.com/embedder.S).M"}}, "a.go:1", nil)

	if len(result.Facts) != 0 || len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != DiagCallUnresolvedSyntheticWrapper {
		t.Fatalf("a call reaching only a wrapper it cannot follow must name the wrapper, not an interface with no implementation: %+v", result)
	}
}

func TestClassifyResolvedReportsACallThatReachesNothingAsAnInterfaceWithNoImplementation(t *testing.T) {
	result := classifyResolved("from", resolvedCallees{}, "a.go:1", nil)

	if len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != DiagCallUnresolvedInterface {
		t.Fatalf("got %+v", result)
	}
}

func TestTheWalkMarksTheCallGraphIncompleteForAWrapperItCannotFollow(t *testing.T) {
	wrapper := callGraphWalk{complete: true, counts: map[string]int{}}
	wrapper.applyClassification(callSiteClassification{Diagnostics: []Diagnostic{{Code: DiagCallUnresolvedSyntheticWrapper}}})
	if wrapper.complete {
		t.Fatal("a wrapper the walk cannot follow left the call graph complete")
	}

	iface := callGraphWalk{complete: true, counts: map[string]int{}}
	iface.applyClassification(callSiteClassification{Diagnostics: []Diagnostic{{Code: DiagCallUnresolvedInterface}}})
	if !iface.complete {
		t.Fatal("an interface call with no implementation made the call graph incomplete")
	}
}

func TestInterfaceReceiver(t *testing.T) {
	pkg := types.NewPackage("example.com/p", "p")
	interfaceMethod := types.NewFunc(token.NoPos, pkg, "M", types.NewSignatureType(nil, nil, nil, nil, nil, false))
	iface := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "I", nil), nil, nil)
	iface.SetUnderlying(types.NewInterfaceType([]*types.Func{interfaceMethod}, nil).Complete())
	concrete := types.NewNamed(types.NewTypeName(token.NoPos, pkg, "T", nil), types.NewStruct(nil, nil), nil)

	tests := []struct {
		name   string
		method *types.Func
		want   bool
	}{
		{"a package-level function has no receiver", types.NewFunc(token.NoPos, pkg, "F", types.NewSignatureType(nil, nil, nil, nil, nil, false)), false},
		{"a concrete method", types.NewFunc(token.NoPos, pkg, "M", types.NewSignatureType(types.NewVar(token.NoPos, pkg, "r", concrete), nil, nil, nil, nil, false)), false},
		{"an interface method", types.NewFunc(token.NoPos, pkg, "M", types.NewSignatureType(types.NewVar(token.NoPos, pkg, "r", iface), nil, nil, nil, nil, false)), true},
	}
	for _, tt := range tests {
		if _, got := interfaceReceiver(tt.method); got != tt.want {
			t.Errorf("%s: interfaceReceiver = %v, want %v", tt.name, got, tt.want)
		}
	}
}
