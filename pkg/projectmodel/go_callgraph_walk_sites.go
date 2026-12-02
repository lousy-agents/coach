package projectmodel

import (
	"go/types"

	"golang.org/x/tools/go/ssa"
)

func (w *callGraphWalk) walkFunction(fn *ssa.Function, root loadedGoRoot, loaded *loadedGoSnapshot, opts CallGraphOptions, httpHandlerIface *types.Interface, callees *calleeResolver) (stop bool) {
	for _, blk := range fn.Blocks {
		if w.walkBlock(fn, blk, root, loaded, opts, httpHandlerIface, callees) {
			return true
		}
	}
	return false
}

func (w *callGraphWalk) walkBlock(fn *ssa.Function, blk *ssa.BasicBlock, root loadedGoRoot, loaded *loadedGoSnapshot, opts CallGraphOptions, httpHandlerIface *types.Interface, callees *calleeResolver) (stop bool) {
	for _, instr := range blk.Instrs {
		site, ok := instr.(ssa.CallInstruction)
		if !ok {
			continue
		}
		if opts.Budgets.MaxGraphEdges > 0 && w.edgesProcessed >= opts.Budgets.MaxGraphEdges {
			w.noteBudgetExceeded(root.dir)
			return true
		}
		w.edgesProcessed++
		w.counts["call_sites_seen"]++
		classification := classifyCallSite(fn, site, loaded.tempDir, httpHandlerIface, callees)
		w.noteFunctionValueCalls(graphNodeID(fn), classification.Diagnostics)
		w.applyClassification(classification)
		w.facts = append(w.facts, literalArgumentFacts(fn, site.Common(), root.localPkgPaths, w.handlerSig)...)
	}
	return false
}

func (w *callGraphWalk) applyClassification(result callSiteClassification) {
	w.facts = append(w.facts, result.Facts...)
	for _, sink := range result.InterfaceSinks {
		w.interfaceSinks[sink.node] = sink.implementations
	}
	for _, d := range result.Diagnostics {
		w.diagnostics = append(w.diagnostics, d)
		w.counts[callSiteDiagnosticCounts[d.Code]]++
		if d.Code == DiagCallUnresolvedSyntheticWrapper {
			// Unlike the other unresolved-call-site classes, the call
			// is known to reach the wrapped method, but the walk cannot
			// follow it there; mark the result incomplete rather than
			// merely diagnosed.
			w.complete = false
		}
	}
}

func (w *callGraphWalk) noteFunctionValueCalls(from string, diagnostics []Diagnostic) {
	for _, d := range diagnostics {
		if d.Code == DiagCallUnresolvedFunctionValue {
			w.functionValues[from] = append(w.functionValues[from], d.Path)
		}
	}
}
