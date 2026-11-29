package projectmodel

import "io/fs"

// goLayerCause says why the layer-bypass search could or could not remove the required layer from the call graph.
type goLayerCause string

const (
	// goLayerApplied: at least one function sits under the layer's prefixes, so the search ran.
	goLayerApplied goLayerCause = "applied"
	// goLayerUnmatched: no package sits under the layer's prefixes, which a policy edit fixes.
	goLayerUnmatched goLayerCause = "unmatched"
	// goLayerWithoutFunction: a package sits under the prefixes but declares no function the search could follow.
	goLayerWithoutFunction goLayerCause = "without_function"
	// goLayerRootFailedToLoad: a package sits under the prefixes, but a root failed to load and no loaded root
	// holds a function of the layer, so the layer's functions may be in the root that failed.
	goLayerRootFailedToLoad goLayerCause = "root_failed_to_load"
)

func (s *loadedGoSnapshot) hasFailedRoot() bool {
	for _, root := range s.roots {
		if root.loadErr != nil {
			return true
		}
	}
	return false
}

func goLayerCauseOf(snapshot fs.FS, opts LayerBypassOptions, layerNodes map[string]bool, anyRootFailed bool) goLayerCause {
	switch {
	case len(opts.RequiredLayer.Prefixes) > 0 && len(layerNodes) > 0:
		return goLayerApplied
	case !goLayerHasPackage(snapshot, opts.RequiredLayer, opts.Roots):
		return goLayerUnmatched
	case anyRootFailed:
		return goLayerRootFailedToLoad
	default:
		return goLayerWithoutFunction
	}
}

// diagnostics adds the diagnostic for the cause alone: unmatched names the layer, a layer without a function is
// ambiguous, and a root that failed to load adds nothing because its own load-failure diagnostic already says why.
// An applied layer is ambiguous only when a node on a followed path had no source position.
func (c goLayerCause) diagnostics(base []Diagnostic, layer BypassLayer, unclassifiedNodeSeen bool) []Diagnostic {
	diagnostics := append([]Diagnostic{}, base...)
	switch c {
	case goLayerUnmatched:
		return append(diagnostics, requiredLayerUnmatchedDiagnostic(layer))
	case goLayerWithoutFunction:
		return append(diagnostics, Diagnostic{Code: DiagLayerBypassAmbiguousLayer})
	case goLayerApplied:
		if unclassifiedNodeSeen && !containsDiagnosticCode(diagnostics, DiagLayerBypassAmbiguousLayer) {
			return append(diagnostics, Diagnostic{Code: DiagLayerBypassAmbiguousLayer})
		}
	}
	return diagnostics
}
