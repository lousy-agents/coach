package projectmodel

import "golang.org/x/tools/go/ssa"

func (w *callGraphWalk) notePassedFunctionValues(fn *ssa.Function, site ssa.CallInstruction, root loadedGoRoot, tempDir string, callees *calleeResolver) {
	passed, ok := passedFunctionValues(site, root.localPkgPaths, callees)
	if !ok {
		return
	}
	targets := passedTargets(passed, callees)
	if len(targets) == 0 {
		return
	}
	from := graphNodeID(fn)
	w.passedValues[from] = append(w.passedValues[from], PassedFunctionValue{
		Path:    relCallSitePath(tempDir, fn.Prog.Fset.Position(site.Pos())),
		Targets: targets,
	})
}
