package doctor

import "slices"

// readScope prepares the checks of a scoped run: it finds out which of the named files hold an import, and admits the
// files that tell whether, and how, Claude Code loads those (consensus panel round 28, Q1). A full run has them all.
func (w *walker) readScope() {
	files := w.scopedFiles()
	if w.scope.asked[claudeSettingsPath] || w.scope.namedLost || slices.ContainsFunc(files, func(file walkedFile) bool { return isLoadedByClaude(file.path) }) {
		w.readScopeSettings()
	}
	w.noteScope(files)
	w.noteLinkableMentions(files)
	for _, file := range slices.Concat(files, w.scope.unwalked) {
		if w.err != nil {
			return
		}
		w.findImportsIn(file)
	}
	for _, holder := range w.scope.holders {
		for _, path := range holder.paths {
			w.addLoadContext(path)
		}
		w.addNamedContext(holder)
	}
	w.leaveLinkableMentionsOpen()
	for _, file := range files {
		if w.awaitsRoots(file) {
			w.addLoadContext(file.path)
		}
	}
	w.classified = nil
}

// scopedFiles returns the files the run was asked about, in path order.
func (w *walker) scopedFiles() []walkedFile {
	files := w.scope.among(slices.Concat(w.files, w.ignoredLoads.files))
	slices.SortFunc(files, compareWalked)
	return files
}

// isLoadedByClaude reports a file that Claude Code loads by its name, unless something stands in for it.
func isLoadedByClaude(path string) bool {
	return isClaudeMemoryFile(path) || baseName(path) == agentsName
}

// readScopeSettings reads claudeMdExcludes, once.
func (w *walker) readScopeSettings() {
	if w.scope.readSettings || w.err != nil {
		return
	}
	w.scope.readSettings = true
	w.addContext(claudeSettingsPath)
	w.classified = nil
	w.readExcludes()
}

// noteScope notes what the run needs of each of files before it reads any.
func (w *walker) noteScope(files []walkedFile) {
	w.noteIgnoredPaths()
	agents := slices.DeleteFunc(slices.Clone(files), func(file walkedFile) bool {
		return !w.spec.isAgentFile(file.path) || w.ignoredLoads.paths[file.path] && !isLoadedByCodex(file.path) && w.isExcludedMemory(file)
	})
	w.noteFrontmatterReaders(agents)
	w.noteReferenceFiles(agents)
	w.noteMentionFiles(w.withSkillCommands(agents))
}
