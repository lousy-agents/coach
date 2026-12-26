package doctor

import (
	"slices"
	"strings"
)

// loadableFiles returns the agent files the walk admitted and those that lookAtIgnored found, in path order, without an
// ignored one that claudeMdExcludes keeps every agent from loading.
func (w *walker) loadableFiles() []walkedFile {
	admitted := w.classification().agents
	w.ignoredLoads.paths = make(map[string]bool, len(w.ignoredLoads.files))
	ignored := []walkedFile{}
	for _, file := range w.ignoredLoads.files {
		if !isLoadedByCodex(file.path) && w.isExcludedMemory(file) {
			w.noticeExcluded(file.path)
			continue
		}
		w.ignoredLoads.paths[file.path] = true
		ignored = append(ignored, file)
	}
	if len(ignored) == 0 {
		return admitted
	}
	files := slices.Concat(admitted, ignored)
	slices.SortFunc(files, func(a, b walkedFile) int { return strings.Compare(a.path, b.path) })
	return files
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
		files = slices.DeleteFunc(slices.Clone(candidates), func(file walkedFile) bool {
			return w.awaitsRoots(file) && !w.imports.loadedPaths[file.path]
		})
	}
	for _, file := range files {
		w.agentReals[file.real] = true
		if w.ignoredLoads.paths[file.path] {
			w.noticeReadThoughIgnored(file.path)
		}
		if w.awaitsRoots(file) {
			w.noteReferenceFile(file)
		}
	}
	return files
}

// isLoadedByCodex reports a file that Codex loads by its name when it starts in the file's folder or below it.
func isLoadedByCodex(path string) bool {
	name := baseName(path)
	return (name == agentsName || name == "AGENTS.override.md") && baseName(folderOf(path)) != ".claude"
}
