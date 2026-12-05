// Package ssaload is pkg/projectmodel's driven adapter for building Go SSA
// programs: it writes an fs.FS snapshot to a temporary directory and loads
// it through golang.org/x/tools/go/packages, which runs the local Go
// toolchain against those files.
package ssaload

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/internal/gitpath"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

// Loader materializes snapshots on disk and builds one SSA program per
// module directory inside them.
type Loader struct{}

// Materialize copies snapshot into a new temporary directory so
// golang.org/x/tools/go/packages (which shells out to the Go toolchain) has
// real files to load; the caller must invoke the returned cleanup func.
func (Loader) Materialize(snapshot fs.FS) (string, func(), error) {
	if err := refuseUncheckablePaths(snapshot); err != nil {
		return "", func() {}, err
	}
	dir, err := os.MkdirTemp("", "projectmodel-callgraph-*")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	if err := os.CopyFS(dir, snapshot); err != nil {
		cleanup()
		// dir is still returned (already removed by cleanup above) so a
		// caller can strip it from err's embedded absolute path before
		// surfacing err in a diagnostic.
		return dir, func() {}, err
	}
	return dir, cleanup, nil
}

// moduleLoadConfig is how the packages of a module in a directory of committed bytes are loaded. The directory
// is not trusted, so go does not fetch and run a toolchain that a committed go.mod names, whatever the caller's
// GOTOOLCHAIN says: the last value of a variable wins. go/packages already passes -buildvcs=false, so go
// stamps no version control information, which would run git there; the acceptance spec for BuildGoCallGraph
// pins that, so a release of go/packages that stopped would fail it.
func moduleLoadConfig(ctx context.Context, moduleDir string) packages.Config {
	return packages.Config{
		Context: ctx,
		Dir:     moduleDir,
		Mode:    packages.LoadSyntax,
		Env:     append(os.Environ(), "GOTOOLCHAIN=local"),
	}
}

// refuseUncheckablePaths is the error for a snapshot that holds a path git would not check out, as a git
// directory: written to disk it would be a repository that git and go's version control stamping take for one,
// whose config names programs git runs. It stops at the first such path and writes nothing.
func refuseUncheckablePaths(snapshot fs.FS) error {
	return fs.WalkDir(snapshot, ".", func(name string, _ fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		return gitpath.RefuseUncheckable(name)
	})
}

// LoadModule loads moduleDir's own packages from dir/moduleDir and builds
// an SSA program for them. The load mode is packages.LoadSyntax: typed
// syntax for the snapshot's own packages, export data for dependencies.
// NeedDeps+NeedSyntax is LoadAllSyntax and would parse the standard library
// (net/http, database/sql, reflect) on every call; StaticCallee and stdlib
// type identity only need those packages' types, not their syntax.
func (Loader) LoadModule(ctx context.Context, dir, moduleDir string) ([]*packages.Package, *ssa.Program, map[string]bool, error) {
	config := moduleLoadConfig(ctx, filepath.Join(dir, filepath.FromSlash(moduleDir)))
	pkgs, err := packages.Load(&config, "./...")
	if err != nil {
		return nil, nil, nil, err
	}
	if len(pkgs) == 0 {
		return nil, nil, nil, fmt.Errorf("no Go packages found under %q", moduleDir)
	}

	localPkgPaths := make(map[string]bool, len(pkgs))
	for _, p := range pkgs {
		localPkgPaths[p.PkgPath] = true
	}

	// InstantiateGenerics builds each instantiation's body, so a type that is only a type argument, or is converted to
	// an interface only inside generic code, is a runtime type the interface dispatch can find.
	prog, _ := ssautil.AllPackages(pkgs, ssa.InstantiateGenerics)
	prog.Build()
	return pkgs, prog, localPkgPaths, nil
}
