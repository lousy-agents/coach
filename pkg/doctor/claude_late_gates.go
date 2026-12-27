package doctor

import "slices"

// openedByReading returns the AGENTS.md files among candidates that Claude Code loads although their folder has a memory
// file with text: it does not count one that it has read already, for a memory file of a folder above (Claude Code
// 2.1.358). A rule above does not make it so.
func (w *walker) openedByReading(loads claudeLoads, candidates []walkedFile) []walkedFile {
	closed := loads.closedFolders(candidates)
	if len(closed) == 0 {
		return nil
	}
	places := w.newImportSessions().memory
	for _, folder := range places {
		folder.rules = nil
	}
	for dir := range closed {
		places.at(dir)
	}
	order := w.newImportOrder()
	order.onFolder = func(dir string) {
		if closed[dir] && loads.hasRead(dir, func(real string) bool {
			file, reached := w.imports.reached[real]
			return reached && order.met.has[file]
		}) {
			loads.open[dir] = true
		}
	}
	if !order.follow(places) {
		return nil
	}
	opened := []walkedFile{}
	for _, file := range candidates {
		if dir, isAgents := agentsFolder(file.path); isAgents && closed[dir] && loads.open[dir] {
			opened = append(opened, file)
		}
	}
	return opened
}

// closedFolders returns the folders below the root with an AGENTS.md or .claude/AGENTS.md that a memory file the run
// read stands in for, when nothing at the root does.
func (c claudeLoads) closedFolders(candidates []walkedFile) map[string]bool {
	closed := map[string]bool{}
	for _, file := range candidates {
		dir, isAgents := agentsFolder(file.path)
		if isAgents && c.isOpen(".") && !c.isOpen(dir) && !c.isUndecided(dir) {
			closed[dir] = true
		}
	}
	return closed
}

// isUndecided reports a folder where the run cannot tell whether a memory file gives text.
func (c claudeLoads) isUndecided(dir string) bool {
	return c.cannotList(dir) || slices.ContainsFunc(claudeMemoryNames, func(name string) bool {
		path := joinRepoPath(dir, name)
		_, found := c.memory[path]
		return !found && c.givesText(path)
	})
}

// hasRead reports whether every memory file in dir that gives text is one the session has read.
func (c claudeLoads) hasRead(dir string, met func(real string) bool) bool {
	return !slices.ContainsFunc(claudeMemoryNames, func(name string) bool {
		path := joinRepoPath(dir, name)
		return c.givesText(path) && !met(c.memory[path].real)
	})
}

// agentsFolder returns the folder that the AGENTS.md or .claude/AGENTS.md at path is for.
func agentsFolder(path string) (dir string, isAgents bool) {
	if baseName(path) != agentsName {
		return "", false
	}
	dir = folderOf(path)
	if baseName(dir) == ".claude" {
		dir = folderOf(dir)
	}
	return dir, true
}
