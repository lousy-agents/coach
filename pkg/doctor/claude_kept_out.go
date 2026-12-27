package doctor

// goThroughKeptOut queues the AGENTS.md files that a memory file stands in for, where Claude Code loads another in a
// folder below. It reads each one before it decides, down to its fourth level of imports, and takes every file on the way
// for read, so that an AGENTS.md below no longer loads it (Claude Code 2.1.358). One that claudeMdExcludes names it does
// not read. The checks go through them last, so that max_edges leaves out nothing else for them.
func (w *walker) goThroughKeptOut(loads claudeLoads, candidates []walkedFile) {
	above := map[string]bool{}
	for _, root := range w.imports.roots {
		dir, isAgents := agentsFolder(root.path)
		for isAgents && dir != "." && !above[dir] {
			above[dir] = true
			dir = folderOf(dir)
		}
	}
	closed := loads.closedFolders(candidates)
	w.imports.mayKeepOut = loads.foldersThatMayKeepOut(above)
	w.imports.pastKeptOut = true
	for _, file := range candidates {
		dir, isAgents := agentsFolder(file.path)
		if !isAgents || !above[dir] || w.isExcludedMemory(file) {
			continue
		}
		w.imports.mayKeepOut[dir] = w.imports.mayKeepOut[dir] || loads.holdsMemory(dir)
		if !closed[dir] {
			continue
		}
		w.imports.keptOut = append(w.imports.keptOut, file)
		w.imports.reach(file.path, file.real, 0)
	}
}

// foldersThatMayKeepOut returns those of folders that may hold an AGENTS.md which Claude Code goes through and leaves out,
// though the walk saw none there.
func (c claudeLoads) foldersThatMayKeepOut(folders map[string]bool) map[string]bool {
	may := map[string]bool{}
	for dir := range folders {
		if c.cannotList(dir) {
			may[dir] = true
		}
	}
	return may
}
