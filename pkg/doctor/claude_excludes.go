package doctor

const claudeSettingsPath = ".claude/settings.json"

// claudeExcludes is what the repository's own .claude/settings.json keeps Claude Code from loading (consensus panel
// round 22, Q3). The settings of the person who runs Claude Code are not in the repository, and .claude/settings.local.json
// is one person's too, so neither counts.
type claudeExcludes []excludePattern

// unknownParents stand for the folders the repository lies in, which the run does not know and Claude Code's patterns
// match too. No name in a pattern is one of them.
const unknownParents = "/\x00unknown-1/\x00unknown-2/\x00unknown-3/"

// isExcluded reports whether a pattern takes in the file at path, by which Claude Code loads it.
func (w *walker) isExcluded(path string) bool {
	for _, pattern := range w.excludes {
		if pattern.excludes(unknownParents+path, w.tick) {
			return true
		}
	}
	return false
}

// noticeExcluded says, among the import checks' notices, that claudeMdExcludes keeps Claude Code from loading the file at
// path.
func (w *walker) noticeExcluded(path string) {
	w.imports.notices = append(w.imports.notices, newNotice(NoticeExcludedAgentFile, path, NoticeDetail{}))
}

// isExcludedMemory is isExcluded for one of Claude Code's memory files. A rule is also excluded by the path of the file a
// link at its own leads to.
func (w *walker) isExcludedMemory(file walkedFile) bool {
	return w.isExcluded(file.path) || file.real != file.path && holdsClaudeRules(file.path) && w.isExcluded(file.real)
}
