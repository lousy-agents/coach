package codesignal

import "github.com/lousy-agents/coach/pkg/semantics"

// densityGateThreshold is the minimum per-file, per-kind finding count
// required before a gated rule (constructor_func, pointer_return) emits any
// signals. Below this threshold the kind is treated the same as an
// unrecognized kind: silently ignored.
const densityGateThreshold = 2

// gatedFindingKinds are Finding.Kind values only surfaced once their
// per-file count (computed independently per side) reaches
// densityGateThreshold.
var gatedFindingKinds = map[string]bool{
	"constructor_func": true,
	"pointer_return":   true,
}

var gatedRuleIDsByKind = map[string]string{
	"constructor_func": "structure.constructor_density",
	"pointer_return":   "structure.pointer_return_density",
}

// ruleRegistry maps semantics.Finding.Kind to the Signal constructor for
// that kind. Kinds absent from this map are silently ignored: this is the
// single dispatch point processHeadResult and extractBaseSignals use, so
// adding a rule means adding an entry here rather than a new conditional.
var ruleRegistry = map[string]func(path string, finding semantics.Finding) Signal{
	"mutates_input":         newHiddenInputMutationSignal,
	"tight_coupling":        newTightCouplingSignal,
	"toctou_check_then_act": newTOCTOUCheckThenActSignal,
}

// densityRuleRegistry maps the gated Finding.Kind values to the constructor of their file-level Signal. A density rule
// is a judgment about a file, so it takes every finding of its kind in the file and yields one Signal.
var densityRuleRegistry = map[string]func(path string, sites []semantics.Finding) Signal{
	"constructor_func": newConstructorDensitySignal,
	"pointer_return":   newPointerReturnDensitySignal,
}

// densityKinds is the order the density rules are applied in, so a report does not depend on map order.
var densityKinds = []string{"constructor_func", "pointer_return"}

// findingCountsByKind counts findings in one side's Findings slice by Kind,
// for use in per-file density gating. Callers must pass only one side's
// findings at a time (fc.Head.Findings or fc.Base.Findings) so gating stays
// independent per side.
func findingCountsByKind(findings []semantics.Finding) map[string]int {
	counts := make(map[string]int, len(findings))
	for _, finding := range findings {
		counts[finding.Kind]++
	}
	return counts
}

// signalsFromFindings maps findings to Signals via ruleRegistry, one for each finding, and gated kinds to one Signal for
// the file via densityRuleRegistry once their count (from findingCountsByKind, in this same findings slice) reaches the
// density threshold.
func signalsFromFindings(path string, findings []semantics.Finding, counts map[string]int) []Signal {
	var signals []Signal
	for _, finding := range findings {
		if newSignal, recognized := ruleRegistry[finding.Kind]; recognized {
			signals = append(signals, newSignal(path, finding))
		}
	}
	for _, kind := range densityKinds {
		if counts[kind] < ruleThreshold(gatedRuleIDsByKind[kind], densityGateThreshold) {
			continue
		}
		signals = append(signals, densityRuleRegistry[kind](path, findingsOfKind(findings, kind)))
	}
	return signals
}

func findingsOfKind(findings []semantics.Finding, kind string) []semantics.Finding {
	var matching []semantics.Finding
	for _, finding := range findings {
		if finding.Kind == kind {
			matching = append(matching, finding)
		}
	}
	return matching
}

// metricsRuleRegistry lists Signal constructors derived from
// semantics.StructuralMetrics rather than Findings. Each entry reports
// ok=false when the metric doesn't cross that rule's threshold. This is the
// single dispatch point signalsFromMetrics uses, mirroring ruleRegistry's
// role for finding-backed rules.
var metricsRuleRegistry = []func(path string, metrics semantics.StructuralMetrics) (Signal, bool){
	newMaxNestingDepthSignal,
	newBranchDensitySignal,
}

// signalsFromMetrics maps one side's StructuralMetrics to Signals via
// metricsRuleRegistry.
func signalsFromMetrics(path string, metrics semantics.StructuralMetrics) []Signal {
	var signals []Signal
	for _, newSignal := range metricsRuleRegistry {
		if signal, ok := newSignal(path, metrics); ok {
			signals = append(signals, signal)
		}
	}
	return signals
}
