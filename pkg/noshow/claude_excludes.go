package noshow

import (
	"maps"
	"slices"
)

const claudeSettingsPath = ".claude/settings.json"

// claudeExcludes is what the repository's own .claude/settings.json keeps Claude Code from loading (consensus panel
// round 22, Q3). The settings of the person who runs Claude Code are not in the repository, and .claude/settings.local.json
// is one person's too, so neither counts.
type claudeExcludes struct {
	patterns []excludePattern
	// above holds, for each pattern, the steps it is at after the path of the folder the repository lies in. The run does not
	// know that path, so its report goes by one that no pattern names, and it works out separately what others would change
	// (checkFolderAssumption).
	above [][]int
}

// unknownFolder is the path of the folder the run takes the repository to lie in. No name in a pattern is one of its names.
const unknownFolder = "/\x00unknown-1/\x00unknown-2/\x00unknown-3"

// add adds pattern, in a repository in folder.
func (e *claudeExcludes) add(pattern excludePattern, folder string, tick func() bool) {
	e.patterns = append(e.patterns, pattern)
	e.above = append(e.above, pattern.steps.after(folder, tick))
}

func (e claudeExcludes) exclude(path string, tick func() bool) bool {
	for i, pattern := range e.patterns {
		if pattern.excludes(e.above[i], path, tick) {
			return true
		}
	}
	return false
}

// isExcluded reports whether a pattern takes in the file at path, by which Claude Code loads it.
func (w *walker) isExcluded(path string) bool {
	if len(w.excludes.patterns) == 0 {
		return false
	}
	excluded, asked := w.asked[path]
	if !asked {
		excluded = w.excludes.exclude(path, w.tick)
		w.asked[path] = excluded
	}
	return excluded
}

// noticeExcluded says, among the import checks' notices, that claudeMdExcludes keeps Claude Code from loading the file at
// path.
func (w *walker) noticeExcluded(path string) {
	if !w.scope.covers(path) {
		return
	}
	w.imports.notices = append(w.imports.notices, newNotice(NoticeExcludedAgentFile, path, NoticeDetail{}))
}

// isExcludedMemory is isExcluded for one of Claude Code's memory files. A rule is also excluded by the path of the file a
// link at its own leads to.
func (w *walker) isExcludedMemory(file walkedFile) bool {
	return w.isExcluded(file.path) || file.real != file.path && holdsClaudeRules(file.path) && w.isExcluded(file.real)
}

// excludesAny reports whether the settings keep Claude Code from loading a file the run asked about.
func (r importReading) excludesAny() bool {
	for _, excluded := range r.asked {
		if excluded {
			return true
		}
	}
	return false
}

// newQuestions returns, sorted, the paths that r asked about and asked does not hold.
func (r importReading) newQuestions(asked []string) []string {
	fresh := maps.Clone(r.asked)
	for _, path := range asked {
		delete(fresh, path)
	}
	return slices.Sorted(maps.Keys(fresh))
}
