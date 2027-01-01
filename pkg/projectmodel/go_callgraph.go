package projectmodel

import (
	"context"
	"io/fs"

	"github.com/lousy-agents/coach/pkg/projectmodel/internal/ssaload"
)

// CallGraphAlgorithm identifies the pinned static-analysis backend
// BuildGoCallGraph uses to resolve calls, so downstream consumers can
// attribute coverage/precision claims to the exact method and x/tools
// version that produced a CallGraphResult's facts. Direct-call resolution
// uses the same StaticCallee()/IsInvoke() definition
// golang.org/x/tools/go/callgraph/static.CallGraph uses; that package is
// also invoked directly, and its node count is recorded in
// Coverage.Counts["callgraph_static_nodes"] as a cross-check. Compiler-generated
// wrappers resolve to the method they wrap and interface calls to their
// implementations (see calleeResolver). The version suffix is pinned to go.mod's golang.org/x/tools requirement; see
// TestCallGraphAlgorithmVersionMatchesGoMod, which fails if they drift.
const CallGraphAlgorithm = "go-callgraph-static@2+golang.org/x/tools@v0.54.0"

// Stable call-site diagnostic codes for CallGraphResult.Coverage.Diagnostics[i].Code.
const (
	// DiagCallUnresolvedInterface marks an interface-method call site with
	// no implementation among the types of the loaded program (see
	// calleeResolver), so the site contributes no CallFact. A site with
	// implementations contributes one CallFact per implementation instead.
	DiagCallUnresolvedInterface = "project_call_unresolved_interface"
	// DiagCallUnresolvedFunctionValue marks a call through a func-typed
	// variable, field, or parameter with no statically known callee.
	DiagCallUnresolvedFunctionValue = "project_call_unresolved_function_value"
	// DiagCallUnresolvedReflection marks a call dispatched through
	// reflect.Value.Call/CallSlice: SSA resolves the callee to that
	// reflect method itself, not to the reflected target, so the site
	// contributes no CallFact.
	DiagCallUnresolvedReflection = "project_call_unresolved_reflection"
	// DiagCallUnresolvedFrameworkRegistration marks a function/handler
	// value passed to a well-known HTTP registration call (net/http's
	// Handle/HandleFunc or (*http.ServeMux).Handle/HandleFunc) rather than
	// invoked directly: the framework invokes it later, at a call site
	// static analysis cannot see.
	DiagCallUnresolvedFrameworkRegistration = "project_call_unresolved_framework_registration"
	// DiagCallUnresolvedSyntheticWrapper marks a call site that reaches a
	// compiler-generated wrapper (fn.Pkg == nil: a bound method value, a
	// method-expression thunk, or a promoted-method wrapper) whose target
	// method has no function to follow: not an interface method, which
	// stands for its implementations, but a method of a package the program
	// never created. Every package the snapshot imports is created, so this
	// guards the resolution rather than describing a construct a Go source
	// can reach. A wrapper whose target resolves contributes CallFacts to it
	// instead (see calleeResolver). The Message names the wrapper.
	DiagCallUnresolvedSyntheticWrapper = "project_call_unresolved_synthetic_wrapper"
	// DiagCallGraphBudgetExceeded marks a call-graph build that stopped
	// before completion because a budget or context deadline was reached.
	DiagCallGraphBudgetExceeded = "project_callgraph_budget_exceeded"
	// DiagCallGraphBuildFailed marks a root whose Go sources could not be
	// loaded/type-checked, so no call-graph facts could be produced for it.
	DiagCallGraphBuildFailed = "project_callgraph_build_failed"
)

// CallGraphOptions bounds one BuildGoCallGraph call. Roots optionally scopes
// the build to specific repository-relative module roots, mirroring
// GoBuildOptions.Roots; when empty, BuildGoCallGraph builds every module
// root discovered under snapshot. Budgets.WallTime, MaxGraphNodes, and
// MaxGraphEdges are enforced here (see GoBudgets); MaxWorkingSetBytes
// remains reserved.
type CallGraphOptions struct {
	Roots   []string
	Budgets GoBudgets
}

// CallGraphResult is the bounded, versioned set of possible-call-reachability
// facts BuildGoCallGraph produces for a Snapshot. It is intentionally
// separate from Model: this is raw call-reachability evidence, not a
// dataflow proof or a Signal, and later work (source/sink registry, path
// traversal) is layered on top of it, not inside it.
type CallGraphResult struct {
	// CallFacts holds one entry per direct, statically resolved call edge
	// from a function in one of the snapshot's own packages. From/To are
	// ssa.Function.RelString(nil) identities ("pkgpath.Func" or
	// "(*pkgpath.Type).Method"): stable, deterministic, and independent of
	// the caller's absolute filesystem layout. Sorted by From then To.
	CallFacts []CallFact
	// InterfaceSinks maps the node of each interface method a call reached whose implementations in the loaded
	// program are all pinned sinks (ReachabilitySinkPatterns) to those implementations, sorted. Such a node is the
	// To of the calls that reach it and has no outgoing CallFact.
	InterfaceSinks map[string][]string
	// FunctionValueCalls maps each node to the positions of the calls it makes through a function value, which have no
	// statically known callee and contribute no CallFact.
	FunctionValueCalls map[string][]string
	// PassedFunctionValues maps each node to the calls it makes that hand function values to a callee outside the
	// analysed packages, with the nodes of the declared functions each call hands over. The callee has no body to
	// read, so no CallFact leads from the call to them.
	PassedFunctionValues map[string][]PassedFunctionValue
	// Algorithm is CallGraphAlgorithm, echoed onto the result so callers do
	// not need to import projectmodel's const block to read it back.
	Algorithm string
	Coverage  Coverage
}

// BuildGoCallGraph builds bounded, deterministic Go call-graph facts for
// every module root under snapshot (or opts.Roots, if set) -- and only
// snapshot. It loads and type-checks the snapshot's Go sources via
// golang.org/x/tools/go/packages, which invokes the local Go toolchain
// against the materialized snapshot; that is expected (unlike root
// discovery, this build has no toolchain-avoidance constraint).
//
// Every ssa.CallInstruction reachable from the snapshot's own packages is
// classified: a direct, statically resolved call -- including one through a
// compiler-generated wrapper whose target method resolves -- contributes a
// CallFact, and an interface call contributes one per implementation (see
// calleeResolver). An interface call with no implementation, an
// unresolved function-value call, a reflect.Value.Call/CallSlice dispatch, a
// function/handler value passed to a recognized HTTP registration call, and
// a call into a wrapper whose target method cannot be resolved each
// contribute no CallFact but do contribute an explicit coverage
// diagnostic/count, so unresolved call sites stay visible rather than
// silently dropped; the unresolved wrapper is also the only one of these
// that marks Coverage.Complete false, since it names a method the call
// certainly reaches but whose route is not followed.
//
// BuildGoCallGraph never returns a non-nil error for a per-root load
// failure or for budget/context exhaustion -- those are reported through
// Coverage.Diagnostics/Coverage.Complete instead, matching BuildGoModel's
// fail-open-with-diagnostics contract. It returns a non-nil error only if
// the snapshot itself cannot be materialized to build against.
func BuildGoCallGraph(ctx context.Context, snapshot fs.FS, opts CallGraphOptions) (CallGraphResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if opts.Budgets.WallTime > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, opts.Budgets.WallTime)
		defer cancel()
	}

	loaded, err := loadGoSnapshot(ctx, ssaload.Loader{}, snapshot, opts.Roots, opts.Budgets)
	if err != nil {
		return CallGraphResult{}, err
	}
	defer loaded.cleanup()
	return buildGoCallGraphFromLoaded(ctx, loaded, opts), nil
}

func buildGoCallGraphFromLoaded(ctx context.Context, loaded *loadedGoSnapshot, opts CallGraphOptions) CallGraphResult {
	walk := newCallGraphWalk(loaded)

	buildResult := func(facts []CallFact, complete bool) CallGraphResult {
		return CallGraphResult{
			CallFacts:            canonicalCallFacts(facts),
			InterfaceSinks:       walk.interfaceSinks,
			FunctionValueCalls:   walk.functionValues,
			PassedFunctionValues: walk.passedValues,
			Algorithm:            CallGraphAlgorithm,
			Coverage: canonicalCoverage(Coverage{
				Phase:       "go_call_graph",
				Complete:    complete,
				Counts:      walk.counts,
				Budgets:     EffectiveGoBudgets(opts.Budgets),
				Diagnostics: walk.diagnostics,
			}),
		}
	}

	if ctx.Err() != nil && len(loaded.roots) == 0 {
		walk.diagnostics = append(walk.diagnostics, Diagnostic{Code: DiagCallGraphBudgetExceeded, Message: ctx.Err().Error()})
		return buildResult(nil, false)
	}

	walk.walkRoots(ctx, loaded, opts)

	if loaded.loadStopped && !containsDiagnosticCode(walk.diagnostics, DiagCallGraphBudgetExceeded) {
		path := ""
		if len(loaded.roots) < len(loaded.moduleDirs) {
			path = loaded.moduleDirs[len(loaded.roots)]
		}
		walk.diagnostics = append(walk.diagnostics, Diagnostic{Code: DiagCallGraphBudgetExceeded, Path: path})
	}

	if walk.truncated {
		walk.complete = false
	}
	return buildResult(walk.facts, walk.complete)
}
