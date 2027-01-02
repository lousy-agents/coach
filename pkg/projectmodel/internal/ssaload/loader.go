// Package ssaload is pkg/projectmodel's driven adapter for building Go SSA
// programs: it writes an fs.FS snapshot to a temporary directory and loads
// it through golang.org/x/tools/go/packages, which runs the local Go
// toolchain against those files.
package ssaload

import (
	"context"
	"errors"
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

// maxSnapshotCopyBytes is the most Materialize writes for one snapshot. The scanned repository decides what a
// revision holds, and one blob named by many paths is written once for each, so without a total a small
// repository can fill the temporary directory.
const maxSnapshotCopyBytes = 512 << 20

// minimumEntryBytes is what a file or directory counts for at least, the space one takes on disk, so that very
// many small ones are limited too.
const minimumEntryBytes = 4 << 10

// ErrSnapshotTooLarge is Materialize's refusal of a snapshot it will not copy. Nothing is left on disk.
var ErrSnapshotTooLarge = errors.New("a copy of the files at this revision would take more than 512 MiB of " +
	"temporary storage, so Coach did not keep one and did not build the Go call graph; remove required_layer from " +
	"the policy to scan without the layer-bypass search, or commit fewer or smaller files")

// Materialize copies snapshot into a new temporary directory so
// golang.org/x/tools/go/packages (which shells out to the Go toolchain) has
// real files to load; the caller must invoke the returned cleanup func.
func (Loader) Materialize(snapshot fs.FS) (string, func(), error) {
	if err := refuseUncopyable(snapshot); err != nil {
		return "", func() {}, err
	}
	dir, err := os.MkdirTemp("", "projectmodel-callgraph-*")
	if err != nil {
		return "", func() {}, err
	}
	cleanup := func() { _ = os.RemoveAll(dir) }
	if err := os.CopyFS(dir, &boundedSnapshot{snapshot: snapshot, remaining: maxSnapshotCopyBytes}); err != nil {
		cleanup()
		if errors.Is(err, ErrSnapshotTooLarge) {
			return "", func() {}, ErrSnapshotTooLarge
		}
		// dir is still returned (already removed by cleanup above) so a
		// caller can strip it from err's embedded absolute path before
		// surfacing err in a diagnostic.
		return dir, func() {}, err
	}
	return dir, cleanup, nil
}

// moduleLoadConfig is how the packages of a module in a directory of committed bytes are loaded. The directory
// is not trusted, so go does not fetch and run a toolchain that a committed go.mod names, whatever the caller's
// GOTOOLCHAIN says: the last value of a variable wins. No package driver is used, because go/packages would run
// the one GOPACKAGESDRIVER or PATH names in place of go. go/packages already passes -buildvcs=false, so go
// stamps no version control information, which would run git there; the acceptance spec for BuildGoCallGraph
// pins that, so a release of go/packages that stopped would fail it.
func moduleLoadConfig(ctx context.Context, moduleDir string) packages.Config {
	return packages.Config{
		Context: ctx,
		Dir:     moduleDir,
		Mode:    packages.LoadSyntax,
		Env:     append(os.Environ(), "GOTOOLCHAIN=local", "GOPACKAGESDRIVER=off"),
	}
}

// refuseUncopyable is the error for a snapshot that must not be written to disk, found before any of it is. A path
// git would not check out, as a git directory, would be a repository that git and go's version control stamping
// take for one, whose config names programs git runs. More than maxSnapshotCopyBytes in total can fill the disk.
func refuseUncopyable(snapshot fs.FS) error {
	var total int64
	return fs.WalkDir(snapshot, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		if err := gitpath.RefuseUncheckable(name); err != nil {
			return err
		}
		size := int64(0)
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				return err
			}
			size = info.Size()
		}
		if total += max(size, minimumEntryBytes); total > maxSnapshotCopyBytes {
			return ErrSnapshotTooLarge
		}
		return nil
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
