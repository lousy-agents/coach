package doctor

import "strings"

// isClaudeMemoryFile reports a CLAUDE.md, .claude/CLAUDE.md or CLAUDE.local.md at any depth, or a Markdown rule
// below a .claude/rules folder.
func isClaudeMemoryFile(path string) bool {
	switch baseName(path) {
	case "CLAUDE.md", "CLAUDE.local.md":
		return true
	}
	return isClaudeRule(path)
}

// isClaudeRule reports a Markdown file below a .claude/rules folder, whatever its name.
func isClaudeRule(path string) bool { return strings.HasSuffix(path, ".md") && holdsClaudeRules(path) }
