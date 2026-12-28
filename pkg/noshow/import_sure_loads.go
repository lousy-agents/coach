package noshow

import "slices"

// loadDoubt is what the run may have missed of how Claude Code goes through its files. It is empty when that is nothing.
type loadDoubt struct {
	// mayMissWays says that Claude Code may load a file by a way that the run does not know.
	mayMissWays bool
	// surelyLoaded holds the real files that Claude Code loads whatever the run missed, or that an import on the way blocks a
	// whole run for. It is nil when the run missed nothing.
	surelyLoaded map[string]bool
}

func (w *walker) newLoadDoubt(order importOrder) loadDoubt {
	doubt := loadDoubt{mayMissWays: w.mayMissWays(order)}
	if doubt.mayMissWays || w.mayMissReads() {
		doubt.surelyLoaded = w.surelyLoaded()
	}
	return doubt
}

// mayMissReads reports a file on any way that the run did not read. Claude Code may read others from there first, also when it
// leaves the file itself out, and so come to one later than the run knows, or take it for loaded.
func (w *walker) mayMissReads() bool {
	return slices.ContainsFunc(w.imports.files, func(file importReach) bool {
		text := w.texts[file.real]
		return file.way < w.spec.Limits.MaxImportHops && (text.err != nil || text.tooLarge)
	})
}

// surelyLoaded follows the imports that get a finding when Claude Code does not come to what they name, from the files that it
// loads by itself. So where it loads less than the run knows, a whole run still blocks, at one of those. An import in code or a
// comment in a list item gets no such finding, and neither does one of a CLAUDE.md, whose AGENTS.md then no longer loads.
func (w *walker) surelyLoaded() map[string]bool {
	targets := map[string][]string{}
	for _, edge := range w.imports.edges {
		if !edge.hidden && edge.fact.Status == EdgeOK {
			targets[edge.fromReal] = append(targets[edge.fromReal], edge.fact.To)
		}
	}
	sure, queue := map[string]bool{}, []string{}
	for _, root := range w.imports.roots[:w.imports.sureRoots] {
		if !w.mayBeTakenForLoaded(root.path) {
			queue = append(queue, root.real)
		}
	}
	for len(queue) > 0 {
		real := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		if !sure[real] {
			sure[real] = true
			queue = append(queue, targets[real]...)
		}
	}
	return sure
}

// mayBeTakenForLoaded reports an AGENTS.md that one of a folder above may name, which Claude Code goes through and leaves out.
func (w *walker) mayBeTakenForLoaded(path string) bool {
	dir, isAgents := agentsFolder(path)
	for isAgents && dir != "." {
		dir = folderOf(dir)
		if w.imports.mayKeepOut[dir] {
			return true
		}
	}
	return false
}
