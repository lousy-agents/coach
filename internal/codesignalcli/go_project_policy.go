package codesignalcli

import (
	"slices"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectconfig"
	"github.com/lousy-agents/coach/pkg/codesignal"
	"github.com/lousy-agents/coach/pkg/projectmodel"
)

// layerPolicyFromConfig translates the already-schema-validated
// projectconfig.Config layers/forbidden_imports into codesignal.LayerPolicy. It is
// language-agnostic (projectconfig.Config/LayerPolicy have no Go- or TS-specific
// fields), so both goProjectBackend and tsProjectBackend share it.
func layerPolicyFromConfig(config projectconfig.Config) codesignal.LayerPolicy {
	layers := make([]codesignal.ArchitectureLayer, len(config.Layers))
	for i, layer := range config.Layers {
		layers[i] = codesignal.ArchitectureLayer{
			Name:     layer.Name,
			Prefixes: append([]string(nil), layer.Prefixes...),
		}
	}
	forbidden := make([]codesignal.ForbiddenLayerImport, len(config.ForbiddenImports))
	for i, f := range config.ForbiddenImports {
		forbidden[i] = codesignal.ForbiddenLayerImport{From: f.From, To: f.To}
	}
	return codesignal.LayerPolicy{Layers: layers, ForbiddenImports: forbidden, ExcludeTypeOnlyEdges: config.ExcludeTypeOnlyEdges}
}

// goBypassLayerFromConfig resolves config.RequiredLayer -- already validated
// by projectconfig.Load to either be empty or name a declared layer -- into
// the projectmodel.BypassLayer BuildGoLayerBypass expects. The second return
// value is false when RequiredLayer is unset, in which case goProjectBackend
// skips the layer-bypass search entirely: BuildGoLayerBypass would otherwise
// treat a zero-value BypassLayer as ambiguous (see
// projectmodel.DiagLayerBypassAmbiguousLayer) and report incomplete coverage
// for a search the config never asked for.
func goBypassLayerFromConfig(config projectconfig.Config) (projectmodel.BypassLayer, bool) {
	if config.RequiredLayer == "" {
		return projectmodel.BypassLayer{}, false
	}
	for _, layer := range config.Layers {
		if layer.Name == config.RequiredLayer {
			return projectmodel.BypassLayer{Name: layer.Name, Prefixes: append([]string(nil), layer.Prefixes...)}, true
		}
	}
	return projectmodel.BypassLayer{}, false
}

// combineProjectCoverage folds bypass (a LayerBypassResult's own Coverage)
// into model (the Go project model's own Coverage): Complete is ANDed, since
// either phase not completing means the combined result cannot claim a
// complete project analysis, and Diagnostics is unioned so bypass's own
// projectmodel-native diagnostics (e.g. a budget-exceeded or unresolved-root
// code) stay visible on the reported Coverage rather than being dropped when
// only one of the two phases actually failed. Phase/Counts/Budgets are kept
// from model: the two phases measure different dimensions (project-model
// build vs. one layer-bypass search), so merging their counts/budgets would
// conflate incomparable numbers rather than clarify anything.
func combineProjectCoverage(model, bypass projectmodel.Coverage) projectmodel.Coverage {
	combined := model
	combined.Complete = model.Complete && bypass.Complete
	if len(bypass.Diagnostics) > 0 {
		combined.Diagnostics = unionDiagnostics(model.Diagnostics, bypass.Diagnostics)
	}
	return combined
}

// goBypassCoverageForFold is what the Go layer-bypass search adds to the project coverage every rule's lifecycle reads:
// all its diagnostics, and its incompleteness only when the required layer matched nothing or was ambiguous, a policy
// cause the layer rules share. A search stopped by its budget or deadline, or by a call it could not follow, ran after
// the import graph was read completely, so it cannot hide a forbidden import; its incompleteness reaches the
// layer-bypass lifecycle and the reported coverage through the bypass phase's own coverage instead (#1211).
func goBypassCoverageForFold(bypass projectmodel.Coverage) projectmodel.Coverage {
	folded := bypass
	folded.Complete = bypass.Complete || !slices.ContainsFunc(bypass.Diagnostics, func(diagnostic projectmodel.Diagnostic) bool {
		return diagnostic.Code == projectmodel.DiagLayerBypassRequiredLayerUnmatched || diagnostic.Code == projectmodel.DiagLayerBypassAmbiguousLayer
	})
	return folded
}

// unionDiagnostics returns the model's diagnostics plus the bypass diagnostics
// the model does not already report. Each model entry absorbs at most one
// identical bypass entry, so a cut-short input that the model and the
// layer-bypass search both see is reported once. Entries the bypass reports on
// its own are kept, including identical ones for distinct call sites. It is a
// multiset difference on purpose: the TypeScript caller's diagnosticsExcluding is
// a set difference (#935), and the two must not be unified.
func unionDiagnostics(model, bypass []projectmodel.Diagnostic) []projectmodel.Diagnostic {
	merged := append([]projectmodel.Diagnostic(nil), model...)
	unabsorbed := append([]projectmodel.Diagnostic(nil), model...)
	for _, diagnostic := range bypass {
		if i := slices.Index(unabsorbed, diagnostic); i >= 0 {
			unabsorbed = slices.Delete(unabsorbed, i, i+1)
			continue
		}
		merged = append(merged, diagnostic)
	}
	return merged
}
