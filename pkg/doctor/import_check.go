package doctor

import "maps"

// checkImports follows the Claude @imports of the files Claude Code loads by itself (claudeLoads), up to
// max_import_hops, reading each real file once, the nearest first, so that max_edges leaves out the farthest
// (docs/doctor/spec.md, "Imports"). Then it works out whether what it takes for granted about Claude Code decides a
// blocking finding. candidates are the files an agent may load, in path order; it returns those of them the run reads.
func (w *walker) checkImports(candidates []walkedFile) []walkedFile {
	noticed := w.imports.noticed
	w.imports = newImportState(w.imports.notices)
	maps.Copy(w.imports.noticed, noticed)
	loads := w.reachLoadedFiles(candidates)
	w.awaitReferences(loads, candidates)
	w.followImports(loads, candidates)
	agents := w.readFiles(candidates)
	w.finishImports()
	if len(w.excludes.patterns) == 0 || w.err != nil {
		return agents
	}
	w.checkExcludesAssumptions(importReading{asked: w.asked, blocking: w.blockingImports(), open: w.openImports()})
	for real := range w.texts {
		w.forgetImportTokens(real)
	}
	return agents
}

// awaitReferences notes, before anything is read, the ignored AGENTS.md files that Claude Code may turn out to load, so
// that none is opened again for its references.
func (w *walker) awaitReferences(loads claudeLoads, candidates []walkedFile) {
	for _, file := range candidates {
		if w.awaitsRoots(file) && loads.isOpen(".") {
			w.noteReferenceFile(file)
		}
	}
}

// followImports reads every file that Claude Code goes through. It learns from what the memory files import which
// AGENTS.md files nothing stands in for after all, and reads last those that something does.
func (w *walker) followImports(loads claudeLoads, candidates []walkedFile) {
	if !w.readQueued() {
		return
	}
	w.imports.sureRoots = len(w.imports.roots)
	for _, file := range w.openedByReading(loads, candidates) {
		w.loadByItself(file)
	}
	if !w.readQueued() {
		return
	}
	w.goThroughKeptOut(loads, candidates)
	w.readQueued()
}

// readQueued reads the files in the queue, and follows again those that a shorter way was found to. It returns false when
// the run must stop.
func (w *walker) readQueued() bool {
	for w.err == nil {
		switch imports := &w.imports; {
		case len(imports.again) > 0:
			file := imports.files[imports.again[0]]
			imports.again = imports.again[1:]
			for _, edge := range imports.edges[file.firstEdge:file.endEdge] {
				imports.follow(edge, file.way, w.spec.Limits.MaxImportHops)
			}
		case imports.read < len(imports.files):
			imports.read++
			if !w.importFile(imports.files[imports.read-1]) {
				return false
			}
		default:
			return true
		}
	}
	return false
}

// finishImports works out what the edges come to: each one's hop by the way Claude Code takes, and what its target holds.
func (w *walker) finishImports() {
	w.placeImports()
	w.keepScopedEdges()
	w.markAliases()
	w.leaveAliasesOpen()
	w.leaveNamedOpen()
	w.noticeImportsOutside()
	w.finishImportEdges()
	w.noticeRuleOrder()
}
