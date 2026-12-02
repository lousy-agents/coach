package projectmodel

import (
	"context"
	"go/types"

	"golang.org/x/tools/go/callgraph/static"
)

// callGraphWalk is the mutable state of one buildGoCallGraphFromLoaded pass.
// It exists so the per-root / per-function / per-site walks can share facts,
// coverage, and budget counters without a labeled break across four loops.
type callGraphWalk struct {
	facts          []CallFact
	interfaceSinks map[string][]string
	functionValues map[string][]string
	// handlerSig is the net/http handler signature in the root being walked, or nil when it imports no net/http.
	handlerSig     *types.Signature
	diagnostics    []Diagnostic
	counts         map[string]int
	complete       bool
	truncated      bool
	nodesProcessed int
	edgesProcessed int
}

func newCallGraphWalk(loaded *loadedGoSnapshot) callGraphWalk {
	return callGraphWalk{
		diagnostics:    append([]Diagnostic{}, loaded.discovery.Diagnostics...),
		interfaceSinks: map[string][]string{},
		functionValues: map[string][]string{},
		complete:       loaded.discovery.Complete,
		truncated:      loaded.loadStopped,
		counts: map[string]int{
			"roots_seen":                        len(loaded.moduleDirs),
			"roots_built":                       0,
			"functions_seen":                    0,
			"call_sites_seen":                   0,
			"unresolved_interface":              0,
			"unresolved_function_value":         0,
			"unresolved_reflection":             0,
			"unresolved_framework_registration": 0,
			"unresolved_synthetic_wrapper":      0,
			"callgraph_static_nodes":            0,
			"ssa_programs_built":                loaded.programsBuilt(),
		},
	}
}

func (w *callGraphWalk) noteBudgetExceeded(path string) {
	w.truncated = true
	w.diagnostics = append(w.diagnostics, Diagnostic{Code: DiagCallGraphBudgetExceeded, Path: path})
}

func (w *callGraphWalk) walkRoots(ctx context.Context, loaded *loadedGoSnapshot, opts CallGraphOptions) {
	for _, root := range loaded.roots {
		if ctx.Err() != nil {
			w.noteBudgetExceeded(root.dir)
			return
		}
		if w.walkRoot(ctx, root, loaded, opts) {
			return
		}
	}
}

func (w *callGraphWalk) walkRoot(ctx context.Context, root loadedGoRoot, loaded *loadedGoSnapshot, opts CallGraphOptions) (stop bool) {
	if root.loadErr != nil {
		w.complete = false
		w.diagnostics = append(w.diagnostics, Diagnostic{Code: DiagCallGraphBuildFailed, Path: root.dir, Message: loadFailureMessage(root.loadErr, loaded.tempDir)})
		return false
	}
	for _, p := range root.pkgs {
		for _, e := range reportedPackageErrors(p) {
			w.complete = false
			w.diagnostics = append(w.diagnostics, Diagnostic{Code: DiagCallGraphBuildFailed, Path: root.dir, Message: stripTempDir(e.Error(), loaded.tempDir)})
		}
	}
	w.counts["roots_built"]++

	// CallFacts deliberately come from the sortedLocalFunctions walk
	// below, not from cg.Nodes/cg.Edges: that walk gives a single,
	// deterministically ordered pass that both resolves direct callees
	// and classifies every unresolved call site (interface, function
	// value, reflection, framework registration, synthetic wrapper) in
	// one place. Walking cg's own maps would reintroduce Go map
	// iteration order and drop the unresolved-site diagnostics; cg is
	// kept only for the pinned static-analysis-backend cross-check
	// below.
	cg := static.CallGraph(root.prog)
	w.counts["callgraph_static_nodes"] += len(cg.Nodes)
	httpHandlerIface := httpHandlerInterface(root.prog, root.pkgs)
	w.handlerSig = httpHandlerFuncSignature(root.prog, root.pkgs)
	callees := newCalleeResolver(root.prog)

	for _, fn := range sortedLocalFunctions(root.prog, root.localPkgPaths) {
		if ctx.Err() != nil {
			w.noteBudgetExceeded(root.dir)
			return true
		}
		if opts.Budgets.MaxGraphNodes > 0 && w.nodesProcessed >= opts.Budgets.MaxGraphNodes {
			w.noteBudgetExceeded(root.dir)
			return true
		}
		w.nodesProcessed++
		w.counts["functions_seen"]++
		if w.walkFunction(fn, root, loaded, opts, httpHandlerIface, callees) {
			return true
		}
	}
	return false
}
