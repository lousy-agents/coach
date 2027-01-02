package codesignalcli

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/revisionfs"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// BuildTypeScriptProjectModel is the production model of a revision that a TypeScript scan evaluates, for a caller
// with no policy yet. A toolchain that is not there is the error PrepareTSRuntime reports.
func BuildTypeScriptProjectModel(ctx context.Context, dir, revision string, roots []string, testOnly func(path string) bool) (projectmodel.Model, error) {
	runtime, cleanup, err := PrepareTSRuntime(ctx, dir, roots)
	if err != nil {
		return projectmodel.Model{}, err
	}
	defer cleanup()

	snapshot, err := revisionfs.New(dir, revision)
	if err != nil {
		return projectmodel.Model{}, fmt.Errorf("coach: building TypeScript snapshot at revision %q: %w", revision, err)
	}
	defer revisionfs.Release(snapshot)

	model, err := projectmodel.BuildTypeScriptModelViaSidecar(ctx, snapshot, projectmodel.SnapshotMeta{Revision: revision}, projectmodel.TSSidecarOptions{
		BinaryPath: runtime.ExecPath,
		Args:       runtime.ExecArgs,
		Dir:        runtime.AnalyzerDir,
		Path:       filepath.Dir(runtime.ExecPath),
		Roots:      roots,
		Timeout:    tsSidecarWallTime,
		Budgets:    tsProjectBudgets,
		TestOnly:   testOnly,
	})
	if err != nil {
		return projectmodel.Model{}, fmt.Errorf("coach: building TypeScript project model at revision %q: %w", revision, err)
	}
	model = projectmodel.ModelInScope(model, testOnly, false)
	model.Coverage.Diagnostics = projectmodel.TypeScriptFrameworkTypesCauses(model.Coverage.Diagnostics, false)
	return model, nil
}
