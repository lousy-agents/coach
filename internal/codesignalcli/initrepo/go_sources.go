package initrepo

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli"
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/revisionfs"
	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
	"github.com/lousy-agents/coach/internal/policyproposal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// GoSources reads the Go project at HEAD through the same model a scan builds, with no go command.
func (r *Repository) GoSources() (policyproposal.Sources, error) {
	typeScript, err := r.hasTypeScript()
	if err != nil {
		return policyproposal.Sources{}, err
	}
	snapshot, err := revisionfs.New(r.root, r.revision)
	if err != nil {
		return policyproposal.Sources{}, fmt.Errorf("reading the HEAD snapshot: %w", err)
	}
	defer revisionfs.Release(snapshot)

	budgets := codesignalcli.GoProjectBudgets()
	discovered, err := projectmodel.DiscoverGoRoots(snapshot, budgets)
	if err != nil {
		return policyproposal.Sources{}, fmt.Errorf("finding Go modules: %w", err)
	}
	if len(discovered.Roots) == 0 {
		return policyproposal.Sources{HasTypeScript: typeScript, Unread: unread(discovered.Coverage)}, nil
	}
	model, err := projectmodel.BuildGoModel(snapshot, projectmodel.SnapshotMeta{Revision: r.revision}, projectmodel.GoBuildOptions{
		Roots:    discovered.Roots,
		Budgets:  budgets,
		TestOnly: sourcescope.IsTestOnlyPath,
	})
	if err != nil {
		return policyproposal.Sources{}, fmt.Errorf("reading Go imports: %w", err)
	}
	files := ownSources(model)
	markMainPackages(snapshot, files)
	return policyproposal.Sources{Files: files, Roots: discovered.Roots, HasTypeScript: typeScript, Unread: unread(model.Coverage)}, nil
}

// ownSources is the model's files that are the project's own production code, each with one entry per statement that
// imports another of the project's packages.
func ownSources(model projectmodel.Model) []policyproposal.File {
	imports := map[string][]string{}
	for _, edge := range model.ImportEdges {
		if edge.Kind != "internal" {
			continue
		}
		file := edge.Site[:strings.LastIndex(edge.Site, ":")]
		imports[file] = append(imports[file], strings.TrimPrefix(edge.To, "package:"))
	}
	var files []policyproposal.File
	for _, file := range model.Files {
		if !sourcescope.IsTestOnlyPath(file.Path) && !notBuilt(file.Path) {
			files = append(files, policyproposal.File{Path: file.Path, Imports: imports[file.Path]})
		}
	}
	return files
}

// notBuilt is whether the Go tool skips a file for the directory it is under.
func notBuilt(file string) bool {
	return slices.ContainsFunc(strings.Split(path.Dir(file), "/"), func(segment string) bool {
		return segment == "node_modules" || strings.HasPrefix(segment, "_")
	})
}

func (r *Repository) hasTypeScript() (bool, error) {
	files, _, err := gitrepo.DiscoverTrackedFiles(r.root, r.revision)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(files, func(file gitrepo.SelectedFile) bool {
		return projectmodel.TypeScriptFirstPartySource(".", file.Path)
	}), nil
}
