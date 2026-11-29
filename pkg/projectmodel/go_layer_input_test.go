package projectmodel

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/packages"
)

const snapshotDir = "/tmp/snapshot"

func rootWith(pkg packages.Package) loadedGoRoot {
	return loadedGoRoot{pkgs: []*packages.Package{&pkg}}
}

func packageAt(dir string, errs ...packages.Error) packages.Package {
	return packages.Package{GoFiles: []string{filepath.Join(snapshotDir, dir, "a.go")}, Errors: errs}
}

var typeErrors = []packages.Error{{Msg: "undefined: x", Kind: packages.TypeError}}

type layerInputCase struct {
	name         string
	cancelled    bool
	stopped      bool
	incomplete   bool
	roots        []loadedGoRoot
	wantCutShort bool
}

func (c layerInputCase) run(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	if c.cancelled {
		cancel()
	}
	defer cancel()
	snapshot := loadedGoSnapshot{tempDir: snapshotDir, discovery: &goProjectDiscovery{Complete: !c.incomplete}, roots: c.roots, loadStopped: c.stopped}
	if got := layerInputIncomplete(ctx, &snapshot, serviceLayer); got != c.wantCutShort {
		t.Fatalf("layerInputIncomplete() = %v, want %v", got, c.wantCutShort)
	}
}

func TestLayerInputIncomplete(t *testing.T) {
	healthy := rootWith(packageAt("pkg/service"))
	tests := []layerInputCase{
		{name: "a complete load is complete", roots: []loadedGoRoot{healthy}},
		{name: "a spent deadline cuts the input short", cancelled: true, roots: []loadedGoRoot{healthy}, wantCutShort: true},
		{name: "a stopped load cuts the input short", stopped: true, roots: []loadedGoRoot{healthy}, wantCutShort: true},
		{name: "a discovery that stopped at a budget cuts the input short", incomplete: true, roots: []loadedGoRoot{healthy}, wantCutShort: true},
		{name: "a root that failed to load cuts the input short", roots: []loadedGoRoot{healthy, {loadErr: errors.New("boom")}}, wantCutShort: true},
		{name: "a package of the layer that does not build cuts the input short", roots: []loadedGoRoot{rootWith(packageAt("pkg/service", typeErrors...))}, wantCutShort: true},
		{name: "a package under a prefix of the layer that does not build counts", roots: []loadedGoRoot{rootWith(packageAt("pkg/service/deep", typeErrors...))}, wantCutShort: true},
		{name: "a package outside the layer that does not build says nothing about it", roots: []loadedGoRoot{rootWith(packageAt("pkg/db", typeErrors...))}},
		{name: "a broken package with no file is not placed in the layer", roots: []loadedGoRoot{rootWith(packages.Package{Errors: typeErrors})}},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

type packageDirCase struct {
	name string
	pkg  packages.Package
	want string
}

func (c packageDirCase) run(t *testing.T) {
	if got := packageDir(snapshotDir, &c.pkg); got != c.want {
		t.Fatalf("packageDir() = %q, want %q", got, c.want)
	}
}

func TestPackageDirFallsBackAcrossFileLists(t *testing.T) {
	tests := []packageDirCase{
		{"go files", packages.Package{GoFiles: []string{snapshotDir + "/a/b.go"}}, "a"},
		{"compiled go files", packages.Package{CompiledGoFiles: []string{snapshotDir + "/c/b.go"}}, "c"},
		{"ignored files", packages.Package{IgnoredFiles: []string{snapshotDir + "/d/b.go"}}, "d"},
		{"no file", packages.Package{}, ""},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

type reportedErrorsCase struct {
	name string
	in   []packages.Error
	want []packages.Error
}

func (c reportedErrorsCase) run(t *testing.T) {
	if got := reportedPackageErrors(&packages.Package{Errors: c.in}); !slices.Equal(got, c.want) {
		t.Fatalf("reportedPackageErrors() = %v, want %v", got, c.want)
	}
}

func TestReportedPackageErrors(t *testing.T) {
	aggregate := packages.Error{Msg: "# example.com/a\na.go:1:1: undefined: x", Kind: packages.ListError}
	typed := packages.Error{Msg: "undefined: x", Kind: packages.TypeError}
	parsed := packages.Error{Msg: "expected }", Kind: packages.ParseError}
	listed := packages.Error{Msg: "no required module provides package example.com/p", Kind: packages.ListError}
	hashed := packages.Error{Msg: "see issue # 5", Kind: packages.ListError}
	tests := []reportedErrorsCase{
		{"the aggregate beside a type error is dropped", []packages.Error{aggregate, typed}, []packages.Error{typed}},
		{"the aggregate beside a parse error is dropped", []packages.Error{aggregate, parsed}, []packages.Error{parsed}},
		{"the aggregate alone is kept", []packages.Error{aggregate}, []packages.Error{aggregate}},
		{"another list error beside a type error is kept", []packages.Error{listed, typed}, []packages.Error{listed, typed}},
		{"a list error that merely mentions a hash is kept", []packages.Error{hashed, typed}, []packages.Error{hashed, typed}},
		{"no error", nil, nil},
	}
	for _, test := range tests {
		t.Run(test.name, test.run)
	}
}

func TestDiagnosticsNotInDropsOnlyTheRepeats(t *testing.T) {
	budget := Diagnostic{Code: DiagLayerBypassBudgetExceeded}
	root := Diagnostic{Code: DiagLayerBypassBudgetExceeded, Path: "a"}
	other := Diagnostic{Code: DiagLayerBypassSourceLoadFailed}

	got := diagnosticsNotIn([]Diagnostic{budget, root, other}, []Diagnostic{budget})

	if !slices.Equal(got, []Diagnostic{root, other}) {
		t.Fatalf("diagnosticsNotIn() = %v", got)
	}
}
