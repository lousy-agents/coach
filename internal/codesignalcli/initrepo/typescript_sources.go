package initrepo

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli"
	"github.com/lousy-agents/coach/internal/codesignalcli/revisionfs"
	"github.com/lousy-agents/coach/internal/codesignalcli/sourcescope"
	"github.com/lousy-agents/coach/internal/policyproposal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// TypeScriptSources reads the TypeScript project at HEAD through the same model a scan builds, with coach's own copy
// of the compiler.
func (r *Repository) TypeScriptSources() (policyproposal.Sources, error) {
	roots, gaps, err := r.typeScriptRoots()
	switch {
	case err != nil:
		return policyproposal.Sources{}, err
	case len(gaps) > 0:
		return policyproposal.Sources{Unread: gaps}, nil
	case len(roots) == 0:
		missing := missingTSConfig()
		return policyproposal.Sources{Missing: &missing}, nil
	}
	model, err := codesignalcli.BuildTypeScriptProjectModel(context.Background(), r.root, r.revision, roots, sourcescope.IsTestOnlyPath)
	if err != nil {
		missing, known := r.missingToolchain(err, roots)
		if !known {
			return policyproposal.Sources{}, err
		}
		return policyproposal.Sources{Missing: &missing}, nil
	}
	gaps, unsupported := unreadTypeScript(model.Coverage)
	files, unfollowed, err := r.withPackages(model, typeScriptOwnSources(model))
	if err != nil {
		return policyproposal.Sources{}, err
	}
	return policyproposal.Sources{Files: files, Roots: roots, Unread: gaps, Unsupported: unsupported, Unfollowed: unfollowed}, nil
}

// typeScriptRoots is the directories with a tsconfig.json, but for those under test and generated code.
func (r *Repository) typeScriptRoots() (roots, gaps []string, err error) {
	snapshot, err := revisionfs.New(r.root, r.revision)
	if err != nil {
		return nil, nil, fmt.Errorf("reading the HEAD snapshot: %w", err)
	}
	defer revisionfs.Release(snapshot)

	discovered, err := projectmodel.DiscoverTSRoots(snapshot, codesignalcli.GoProjectBudgets())
	if err != nil {
		return nil, nil, fmt.Errorf("finding TypeScript projects: %w", err)
	}
	roots = slices.DeleteFunc(discovered.Roots, func(root string) bool {
		return root != "." && policyproposal.LeftOutOfDerivation(root)
	})
	return roots, unread(discovered.Coverage), nil
}

// typeScriptOwnSources is the model's production files, each with one entry per statement that imports another of the
// project's files.
func typeScriptOwnSources(model projectmodel.Model) []policyproposal.File {
	imports := map[string][]string{}
	for _, edge := range model.ImportEdges {
		// A snapshot resolution is an import of one of the project's own files.
		if edge.Resolution != "snapshot" {
			continue
		}
		file := strings.TrimPrefix(edge.From, "file:")
		imports[file] = append(imports[file], path.Dir(strings.TrimPrefix(edge.To, "file:")))
	}
	var files []policyproposal.File
	for _, file := range model.Files {
		if !sourcescope.IsTestOnlyPath(file.Path) && projectmodel.TypeScriptFirstPartySource(".", file.Path) {
			files = append(files, policyproposal.File{Path: file.Path, Imports: imports[file.Path]})
		}
	}
	return files
}
