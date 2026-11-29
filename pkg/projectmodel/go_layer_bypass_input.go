package projectmodel

import (
	"context"
	"path"
	"path/filepath"
	"slices"

	"golang.org/x/tools/go/packages"

	"github.com/lousy-agents/coach/pkg/domain"
)

// layerInputIncomplete says the data the layer's functions would come from was cut short: a root failed to load, the
// discovery stopped at a budget, the deadline was reached, or a package of the layer does not build. The cut has its
// own diagnostic, so the layer is not reported as ambiguous or unmatched for it.
func layerInputIncomplete(ctx context.Context, loaded *loadedGoSnapshot, layer BypassLayer) bool {
	return ctx.Err() != nil || loaded.loadStopped || !loaded.discovery.Complete || loaded.hasFailedRoot() || loaded.hasBrokenPackageUnder(layer)
}

func (s *loadedGoSnapshot) hasFailedRoot() bool {
	for _, root := range s.roots {
		if root.loadErr != nil {
			return true
		}
	}
	return false
}

// hasBrokenPackageUnder reports a package with errors whose directory sits under the layer's prefixes. A package
// outside them says nothing about the layer, so a layer that holds only types stays ambiguous beside it.
func (s *loadedGoSnapshot) hasBrokenPackageUnder(layer BypassLayer) bool {
	return slices.ContainsFunc(s.roots, func(root loadedGoRoot) bool {
		return slices.ContainsFunc(root.pkgs, func(p *packages.Package) bool {
			return len(p.Errors) > 0 && domain.AnyLayerPrefixContains(layer.Prefixes, packageDir(s.tempDir, p))
		})
	})
}

func packageDir(tempDir string, p *packages.Package) string {
	for _, files := range [][]string{p.GoFiles, p.CompiledGoFiles, p.IgnoredFiles} {
		if len(files) == 0 {
			continue
		}
		if rel, err := filepath.Rel(tempDir, files[0]); err == nil {
			return path.Dir(filepath.ToSlash(rel))
		}
	}
	return ""
}
