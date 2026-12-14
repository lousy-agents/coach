package domain

// LayerBypassAlgorithm identifies the Go layer-bypass traversal.
const LayerBypassAlgorithm = "go-layer-bypass-registry@4"

// TSLayerBypassAlgorithm identifies the TypeScript layer-bypass traversal.
const TSLayerBypassAlgorithm = "ts-layer-bypass-registry@1"

// Stable diagnostic codes for LayerBypassResult.Coverage.Diagnostics[i].Code.
const (
	DiagLayerBypassBudgetExceeded   = "project_layer_bypass_budget_exceeded"
	DiagLayerBypassSourceLoadFailed = "project_layer_bypass_source_load_failed"
	// DiagLayerBypassAmbiguousLayer marks a required layer whose package holds
	// no function the search follows, or a function on a followed path with no
	// source position, so the layer it belongs to was never decided. Witnesses
	// for that run are suppressed rather than reporting an ordinary reachable
	// path as a bypass. A layer that matches no package or file carries
	// DiagLayerBypassRequiredLayerUnmatched alone.
	DiagLayerBypassAmbiguousLayer = "project_layer_bypass_ambiguous_layer"
	// DiagLayerBypassRequiredLayerUnmatched marks a required layer with no
	// prefixes, or whose prefixes match no package or file; it is the only
	// layer-bypass diagnostic for that cause. Its Message names the layer and
	// says what to fix.
	DiagLayerBypassRequiredLayerUnmatched = "project_layer_bypass_required_layer_unmatched"
	// DiagLayerBypassFunctionValueNotFollowed names a call through a function
	// value that a source reaches on the search graph. The search does not
	// follow it, so a bypass through it is not ruled out; it is a stated bound
	// and leaves Coverage.Complete as it was. Path is the call's position, and
	// Message names the function that makes the call and the first source, by
	// name, that reaches it.
	DiagLayerBypassFunctionValueNotFollowed = "project_layer_bypass_function_value_not_followed"
	// DiagLayerBypassFunctionValuePassedNotFollowed names a call that hands a
	// function value to a callee outside the analysed packages (a literal, a
	// named function or a method value), made by a function a source reaches on
	// the search graph, where the handed function reaches a sink on that graph.
	// The callee is not walked, so a bypass through it is not ruled out; it is
	// a stated bound and leaves Coverage.Complete as it was. A call whose handed
	// function reaches no sink raises nothing. Path and Message are as for
	// DiagLayerBypassFunctionValueNotFollowed.
	DiagLayerBypassFunctionValuePassedNotFollowed = "project_layer_bypass_function_value_passed_not_followed"
	// DiagLayerBypassNoSources marks a search whose source walk read every root
	// and found no route handler, so no path was searched and Coverage.Complete
	// is false: an empty result would otherwise read as a program with no bypass.
	DiagLayerBypassNoSources = "project_layer_bypass_no_sources"
)

// LayerBypassConfidence classifies how a LayerBypassWitness's Path was
// derived.
type LayerBypassConfidence string

// LayerBypassConfidenceHigh is the only confidence at which a witness is
// emitted: every hop is a direct, statically resolved edge and the required
// layer was unambiguous.
const LayerBypassConfidenceHigh LayerBypassConfidence = "high"

// LayerBypassStep is one node in a LayerBypassWitness's Path, ordered from
// source to sink. Path and Line carry that node's repository-relative
// declaration position so a consumer can anchor on source instead of the
// NodeID alone. Both stay zero when the node has no resolvable local
// position, which is expected for a stdlib sink.
type LayerBypassStep struct {
	NodeID string `json:"node_id"`
	Path   string `json:"path,omitempty"`
	Line   int    `json:"line,omitempty"`
}

// BypassLayer names a required intermediate layer and its repository-relative
// directory prefixes. "." matches every directory; otherwise a prefix matches
// a directory that equals it or has it as a "/"-separated ancestor.
type BypassLayer struct {
	Name     string
	Prefixes []string
}

// LayerBypassWitness is one layer-bypass observation: a statically resolved
// call path from Source to Sink that survives removing every node classified
// under RequiredLayer. Absence of a witness means only that no bypass path
// was found within this run's coverage.
type LayerBypassWitness struct {
	ID     string `json:"id"`
	Source string `json:"source"`
	Sink   string `json:"sink"`
	// SinkImplementations names, sorted, the pinned sinks that implement Sink when Sink is an interface method
	// whose implementations in the loaded program are all pinned sinks; it is empty when Sink is itself a pinned sink.
	SinkImplementations []string              `json:"sink_implementations,omitempty"`
	RequiredLayer       string                `json:"required_layer"`
	Path                []LayerBypassStep     `json:"path"`
	Confidence          LayerBypassConfidence `json:"confidence"`
	AlgorithmVersion    string                `json:"algorithm_version"`
}

// LayerBypassResult is the bounded set of LayerBypassWitnesses for a
// snapshot, plus the coverage of that search.
type LayerBypassResult struct {
	Witnesses []LayerBypassWitness
	Sources   []string
	Algorithm string
	Coverage  Coverage
}
