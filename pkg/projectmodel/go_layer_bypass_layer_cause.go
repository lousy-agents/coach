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
	// goLayerInputIncomplete: a package sits under the prefixes, but the input was cut short (a root failed to load,
	// a package of the layer does not build, or a budget or deadline was reached) and no loaded root holds a function
	// of the layer, so the layer's functions may be in what was not read. The cut has its own diagnostic.
	goLayerInputIncomplete goLayerCause = "input_incomplete"
)

func goLayerCauseOf(snapshot fs.FS, opts LayerBypassOptions, layerNodes map[string]bool, inputIncomplete bool) goLayerCause {
	switch {
	case len(opts.RequiredLayer.Prefixes) > 0 && len(layerNodes) > 0:
		return goLayerApplied
	case !goLayerHasPackage(snapshot, opts.RequiredLayer, opts.Roots):
		return goLayerUnmatched
	case inputIncomplete:
		return goLayerInputIncomplete
	default:
		return goLayerWithoutFunction
	}
}

// diagnostics adds the diagnostic for the cause alone: unmatched names the layer, a layer without a function is
// ambiguous, and a layer whose input was cut short adds nothing because the cut's own diagnostic already says why.
// An applied layer is ambiguous only when a node on a followed path had no source position.
func (c goLayerCause) diagnostics(base []Diagnostic, layer BypassLayer, unclassifiedNodeSeen bool) []Diagnostic {
	diagnostics := append([]Diagnostic{}, base...)
	switch c {
	case goLayerUnmatched:
		return append(diagnostics, requiredLayerUnmatchedDiagnostic(layer, goRequiredLayerUnmatched))
	case goLayerWithoutFunction:
		return append(diagnostics, Diagnostic{Code: DiagLayerBypassAmbiguousLayer})
	case goLayerApplied:
		if unclassifiedNodeSeen && !containsDiagnosticCode(diagnostics, DiagLayerBypassAmbiguousLayer) {
			return append(diagnostics, Diagnostic{Code: DiagLayerBypassAmbiguousLayer})
		}
	}
	return diagnostics
}
