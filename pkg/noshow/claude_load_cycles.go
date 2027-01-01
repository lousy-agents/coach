package noshow

// rulesInCycle is a folder of rules that is, or lies below, a link that the walk did not follow, and the real folder it
// leads to.
type rulesInCycle struct {
	path, real string
}

// addThroughCycle notes the memory files that Claude Code finds below link, a .claude folder or a folder of rules that
// leads to a folder it lies in, which the walk therefore did not enter. The files have another path, where the walk saw
// them, but at that one Claude Code may not load them (Claude Code 2.1.358).
func (c *claudeLoads) addThroughCycle(link string) {
	rules := link
	if baseName(link) == ".claude" {
		rules = joinRepoPath(link, "rules")
		c.addMemoryAt(joinRepoPath(link, "CLAUDE.md"))
		if holdsClaudeRules(link) {
			c.addRulesAt(link)
		}
	}
	if holdsClaudeRules(rules) {
		c.addRulesAt(rules)
	}
}

func (c *claudeLoads) addMemoryAt(path string) {
	if target, ok := c.w.resolveImportTarget(".", path); ok && target.status == EdgeOK {
		c.addFound(walkedFile{path: path, real: target.real})
	}
}

// addRulesAt notes the folder that rules leads to.
func (c *claudeLoads) addRulesAt(rules string) {
	if folder, ok := c.w.resolveImportTarget(".", rules); ok && folder.mode.IsDir() {
		c.rulesInCycles = append(c.rulesInCycles, rulesInCycle{path: rules, real: folder.real})
	}
}

func (c *claudeLoads) addFound(file walkedFile) {
	c.throughCycles = append(c.throughCycles, file)
	c.memory[file.path] = file
}
