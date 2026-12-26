package doctor

// isOpen reports whether no memory file in dir gives Claude Code text to load. Where the run cannot tell, one does: the
// notice of what hides the answer leaves the run incomplete.
func (c claudeLoads) isOpen(dir string) bool {
	open, decided := c.open[dir]
	if !decided {
		open = !c.holdsMemory(dir)
		c.open[dir] = open
	}
	return open
}

func (c claudeLoads) holdsMemory(dir string) bool {
	if c.cannotList(dir) {
		return true
	}
	for _, name := range claudeMemoryNames {
		if c.givesText(joinRepoPath(dir, name)) {
			return true
		}
	}
	return false
}

// cannotList reports a folder where a memory file may be that the walk did not see.
func (c claudeLoads) cannotList(dir string) bool {
	claude := joinRepoPath(dir, ".claude")
	return c.cut[dir] || c.cut[claude] || c.unread[claude]
}

// givesText reports whether the memory file at path gives, or may give, Claude Code text to load.
func (c claudeLoads) givesText(path string) bool {
	file, found := c.memory[path]
	switch {
	case !found:
		return c.unread[path] && !c.w.isExcluded(path)
	case c.w.isExcludedMemory(file):
		return false
	}
	text, ok := c.w.importText(file.real)
	return !ok || !text.blank
}
