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
	return policyproposal.Sources{Files: typeScriptOwnSources(model), Roots: roots, Unread: gaps, Unsupported: unsupported}, nil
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
	imports, unresolved := map[string][]string{}, map[string][]string{}
	for _, edge := range model.ImportEdges {
		file := strings.TrimPrefix(edge.From, "file:")
		switch edge.Resolution {
		// A snapshot resolution is an import of one of the project's own files.
		case "snapshot":
			imports[file] = append(imports[file], path.Dir(strings.TrimPrefix(edge.To, "file:")))
		case "unresolved":
			if specifier := strings.TrimPrefix(edge.To, "unresolved:"); !namesAsset(specifier) {
				unresolved[file] = append(unresolved[file], specifier)
			}
		}
	}
	var files []policyproposal.File
	for _, file := range model.Files {
		if !sourcescope.IsTestOnlyPath(file.Path) && projectmodel.TypeScriptFirstPartySource(".", file.Path) {
			files = append(files, policyproposal.File{Path: file.Path, Imports: imports[file.Path], Unresolved: unresolved[file.Path]})
		}
	}
	return files
}

// assetExtensions is the list in js/semantics/src/project-sidecar/base-url-edges.ts: an import ending in one names
// data rather than code.
var assetExtensions = strings.Fields(".css .scss .sass .less .styl .svg .png .jpg .jpeg .gif .webp .avif .ico .bmp .woff .woff2 .ttf .eot .mp3 .mp4 .webm .wav .html .md .txt .graphql .gql .yaml .yml .json")

func namesAsset(specifier string) bool {
	name, _, _ := strings.Cut(specifier, "?")
	return slices.Contains(assetExtensions, strings.ToLower(path.Ext(name)))
}
