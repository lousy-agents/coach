package noshow

import (
	"slices"
)

// loadableFiles returns the agent files the walk admitted and those that lookAtIgnored found, in path order, without an
// ignored one that claudeMdExcludes keeps every agent from loading.
func (w *walker) loadableFiles() []walkedFile {
	files, excluded := w.candidates()
	for _, file := range excluded {
		w.noticeExcluded(file.path)
	}
	w.noteIgnoredPaths()
	for _, file := range excluded {
		delete(w.ignoredLoads.paths, file.path)
	}
	return files
}

func (w *walker) noteIgnoredPaths() {
	w.ignoredLoads.paths = make(map[string]bool, len(w.ignoredLoads.files))
	for _, file := range w.ignoredLoads.files {
		w.ignoredLoads.paths[file.path] = true
	}
}

// candidates returns those files, and the ignored ones it left out for claudeMdExcludes.
func (w *walker) candidates() (files, excluded []walkedFile) {
	admitted := w.classification().agents
	ignored := []walkedFile{}
	for _, file := range w.ignoredLoads.files {
		if !isLoadedByCodex(file.path) && w.isExcludedMemory(file) {
			excluded = append(excluded, file)
		} else {
			ignored = append(ignored, file)
		}
	}
	if len(ignored) == 0 {
		return admitted, excluded
	}
	files = slices.Concat(admitted, ignored)
	slices.SortFunc(files, compareWalked)
	return files, excluded
}

// awaitsRoots reports an ignored file that only Claude Code may load, where no memory file stands in for it, so that
// whether the run reads it is not known before the roots are.
func (w *walker) awaitsRoots(file walkedFile) bool {
	return w.ignoredLoads.paths[file.path] && !isClaudeMemoryFile(file.path) && !isLoadedByCodex(file.path)
}

// readFiles returns candidates without the ignored files that no agent loads after all, gives each other ignored one the
// notice that says the run reads it, and notes the real files behind them all.
func (w *walker) readFiles(candidates []walkedFile) []walkedFile {
	files := candidates
	if len(w.ignoredLoads.paths) > 0 {
		files = slices.DeleteFunc(slices.Clone(candidates), w.dropUnloaded)
	}
	files = w.scope.among(files)
	for _, file := range files {
		w.agentReals[file.real] = true
		if w.ignoredLoads.paths[file.path] {
			w.noticeReadThoughIgnored(file.path)
		}
	}
	return files
}

// dropUnloaded reports an ignored file that Claude Code turned out not to load, whose references it forgets.
func (w *walker) dropUnloaded(file walkedFile) bool {
	if !w.awaitsRoots(file) || w.imports.loadedPaths[file.path] {
		return false
	}
	w.references.forget(file)
	return true
}

// isLoadedByCodex reports a file that Codex loads by its name when it starts in the file's folder or below it.
func isLoadedByCodex(path string) bool {
	name := baseName(path)
	return (name == agentsName || name == "AGENTS.override.md") && baseName(folderOf(path)) != ".claude"
}
