package doctor

// checkAgentFiles runs the import checks, then reads each agent file the walk admitted, and each that an ignore rule left
// out though an agent loads it by name, in path order, and applies the text and frontmatter rules (DR-10,
// docs/doctor/spec.md, "Text", "Frontmatter" and "Imports"). The references of each instruction file are checked at the
// first path the rule reads it at ("References"). A file that cannot be read gets an unreadable-file notice, and one
// larger than max_file_bytes a limit-reached notice: an empty list of findings must never read as all clear (DR-8). Each
// real file is read once, however many paths links give it, and the result is reused at every path, a .gitignore the
// matcher read included (consensus panel Q16). A path whose .gitignore already got its unreadable-file or max_file_bytes
// notice gets no second one. Each agent path counts as a step, a path whose file was read already included, so a deadline
// lands inside a fan of links too (review round 2, R2-H1).
func (w *walker) checkAgentFiles() {
	w.readExcludes()
	candidates := w.loadableFiles()
	w.excuseExcludedLinks()
	w.settleDanglingLinks()
	w.noteFrontmatterReaders(candidates)
	w.noteReferenceFiles(candidates)
	w.noteMentionFiles(candidates)
	defer w.finishReferences()
	agents := w.checkImports(candidates)
	if w.err != nil {
		return
	}
	for _, file := range agents {
		if !w.tick() {
			return
		}
		text, ok := w.agentText(file.real)
		if !ok {
			return
		}
		w.checkAgentText(file, text)
		w.checkReferences(file)
	}
	w.readMentionsInCycles()
	w.settleMentions()
}

// facts lists the agent files the walk admitted and counts every admitted file; it lists them all only when the
// caller asked.
func (w *walker) facts(listFiles bool) Facts {
	facts := Facts{AgentFiles: []string{}, FileCount: len(w.files), ApplyTo: w.applyTo.facts(), RulePaths: w.rulePaths.facts(), Edges: w.importFacts()}
	if listFiles {
		facts.Files = make([]string, 0, len(w.files))
	}
	classes := w.classification()
	for _, file := range classes.agents {
		facts.AgentFiles = append(facts.AgentFiles, file.path)
	}
	for _, file := range classes.sorted {
		if listFiles {
			facts.Files = append(facts.Files, file.path)
		}
	}
	return facts
}
