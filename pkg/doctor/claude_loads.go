package doctor

import "strings"

// agentsName is the one spelling of AGENTS.md that Claude Code reads (DR-5).
const agentsName = "AGENTS.md"

// claudeMemoryNames are the files whose presence makes Claude Code read them instead of AGENTS.md, by its default
// precedence.
var claudeMemoryNames = []string{"CLAUDE.md", ".claude/CLAUDE.md", "CLAUDE.local.md"}

// claudeLoads decides which agent paths are roots of the Claude import checks: Claude Code's memory files, which the
// memory page gives import semantics, and an AGENTS.md where Claude reads it by default (docs/doctor/spec.md,
// "Imports"; consensus panel rounds 12 and 13, Q24, Q26, Q27). Commands, subagents and skills are not roots. The
// run's root stands for the working directory, and the library reads no user setting that changes the precedence.
type claudeLoads struct {
	// named holds every path at which the walk saw an entry that is not a folder: each admitted file, and each path
	// a notice names, such as an ignored, dangling or unreadable entry, so a CLAUDE.local.md that git ignores counts.
	named map[string]bool
	// cut holds the folders whose listing the walk could not read whole, where a name may be missing from named.
	cut   map[string]bool
	inUse bool
}

func newClaudeLoads(files []walkedFile, notices []Notice, claudeInUse bool) claudeLoads {
	loads := claudeLoads{named: make(map[string]bool, len(files)), cut: map[string]bool{}, inUse: claudeInUse}
	for _, file := range files {
		loads.named[file.path] = true
	}
	for _, notice := range notices {
		loads.named[notice.Path] = true
		if notice.Code == NoticeLimitReached || notice.Code == NoticeUnreadableDirectory {
			loads.cut[notice.Path] = true
		}
	}
	return loads
}

func (c claudeLoads) loads(path, harness string) bool {
	if baseName(path) != agentsName {
		return harness == "claude" && isClaudeMemoryFile(path)
	}
	if !c.inUse || underAgentsFolder(path) || c.mayHoldClaudeMemory(".") {
		return false
	}
	switch dir := folderOf(path); {
	case dir == "." || dir == ".claude":
		return true
	case baseName(dir) == ".claude":
		return false
	default:
		return !c.mayHoldClaudeMemory(dir)
	}
}

// isClaudeMemoryFile reports a CLAUDE.md, .claude/CLAUDE.md or CLAUDE.local.md at any depth, or a Markdown rule
// below a .claude/rules folder.
func isClaudeMemoryFile(path string) bool {
	switch baseName(path) {
	case "CLAUDE.md", "CLAUDE.local.md":
		return true
	}
	return strings.HasSuffix(path, ".md") && (strings.HasPrefix(path, ".claude/rules/") || strings.Contains(path, "/.claude/rules/"))
}

// mayHoldClaudeMemory reports whether dir holds, or may hold, one of claudeMemoryNames: the walk saw an entry by that
// name that is not a folder, saw .claude only as an entry it could not list, or could not list dir whole. An unclear
// folder counts as holding one, so the AGENTS.md it governs keeps check-failed and the run is never falsely complete.
func (c claudeLoads) mayHoldClaudeMemory(dir string) bool {
	if c.cut[dir] || c.named[joinRepoPath(dir, ".claude")] {
		return true
	}
	for _, name := range claudeMemoryNames {
		if c.named[joinRepoPath(dir, name)] {
			return true
		}
	}
	return false
}

// underAgentsFolder reports a path below a .agents folder, which Claude Code never reads.
func underAgentsFolder(path string) bool {
	return path == ".agents" || strings.HasPrefix(path, ".agents/") || strings.Contains(path, "/.agents/")
}
