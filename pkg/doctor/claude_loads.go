package doctor

import "strings"

// agentsName is the one spelling of AGENTS.md that Claude Code reads (DR-5).
const agentsName = "AGENTS.md"

// claudeMemoryNames are the files whose presence in a folder makes Claude Code read them instead of that folder's
// AGENTS.md, by its default precedence.
var claudeMemoryNames = []string{"CLAUDE.md", ".claude/CLAUDE.md", "CLAUDE.local.md"}

// claudeLoads decides which agent paths Claude Code loads itself: the files Claude owns, except an AGENTS.md, and an
// AGENTS.md where Claude reads it by default, when Claude is in use and the folder it stands for holds none of
// claudeMemoryNames (docs/doctor/spec.md, "Imports"; consensus panel round 12, Q24). The run's root stands for the
// working directory, and the library reads no user setting that changes the precedence.
type claudeLoads struct {
	files map[string]bool
	inUse bool
}

func newClaudeLoads(files []walkedFile, claudeInUse bool) claudeLoads {
	paths := make(map[string]bool, len(files))
	for _, file := range files {
		paths[file.path] = true
	}
	return claudeLoads{files: paths, inUse: claudeInUse}
}

func (c claudeLoads) loads(path, harness string) bool {
	if baseName(path) != agentsName {
		return harness == "claude"
	}
	return c.inUse && !underAgentsFolder(path) && !c.hasClaudeMemory(agentsFolder(path))
}

// agentsFolder is the folder an AGENTS.md stands for: its own, or, for one in a .claude folder, the folder that holds
// that .claude.
func agentsFolder(path string) string {
	dir := folderOf(path)
	if baseName(dir) == ".claude" {
		return folderOf(dir)
	}
	if dir == ".claude" {
		return "."
	}
	return dir
}

func (c claudeLoads) hasClaudeMemory(dir string) bool {
	for _, name := range claudeMemoryNames {
		if c.files[joinRepoPath(dir, name)] {
			return true
		}
	}
	return false
}

// underAgentsFolder reports a path below a .agents folder, which Claude Code never reads.
func underAgentsFolder(path string) bool {
	return path == ".agents" || strings.HasPrefix(path, ".agents/") || strings.Contains(path, "/.agents/")
}
