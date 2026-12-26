package doctor

import "strings"

// addThroughCycle notes the memory files that Claude Code finds below link, a .claude folder or a folder of rules that
// leads to a folder it lies in, which the walk therefore did not enter. The files have another path, where the walk saw
// them, but at that one Claude Code may not load them (Claude Code 2.1.358).
func (c *claudeLoads) addThroughCycle(link string) {
	rules := link
	if baseName(link) == ".claude" {
		rules = joinRepoPath(link, "rules")
		c.addMemoryAt(joinRepoPath(link, "CLAUDE.md"))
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

// addRulesAt notes every Markdown file below the folder that rules leads to.
func (c *claudeLoads) addRulesAt(rules string) {
	folder, ok := c.w.resolveImportTarget(".", rules)
	if !ok || !folder.mode.IsDir() {
		return
	}
	for _, file := range c.w.classification().sorted {
		if !c.w.tick() {
			return
		}
		name := file.path
		if folder.real != "." {
			name = strings.TrimPrefix(name, folder.real+"/")
		}
		if strings.HasSuffix(name, ".md") && (folder.real == "." || len(name) < len(file.path)) {
			c.addFound(walkedFile{path: joinRepoPath(rules, name), real: file.real})
		}
	}
}

func (c *claudeLoads) addFound(file walkedFile) {
	c.throughCycles = append(c.throughCycles, file)
	if name := baseName(file.path); name == "CLAUDE.md" || name == "CLAUDE.local.md" {
		c.memory[file.path] = file
	}
}
