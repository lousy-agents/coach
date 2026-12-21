package doctor

import "strings"

// isClaudeMemoryFile reports a CLAUDE.md, .claude/CLAUDE.md or CLAUDE.local.md at any depth, or a Markdown rule
// below a .claude/rules folder.
func isClaudeMemoryFile(path string) bool {
	switch baseName(path) {
	case "CLAUDE.md", "CLAUDE.local.md":
		return true
	}
	return strings.HasSuffix(path, ".md") && (strings.HasPrefix(path, ".claude/rules/") || strings.Contains(path, "/.claude/rules/"))
}

// underAgentsFolder reports a path below a .agents folder, which Claude Code never reads.
func underAgentsFolder(path string) bool {
	return path == ".agents" || strings.HasPrefix(path, ".agents/") || strings.Contains(path, "/.agents/")
}
