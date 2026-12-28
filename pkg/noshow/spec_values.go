package noshow

import (
	"io/fs"
	"strings"
)

// The closed sets of values spec fields take. A value outside its set fails decoding.
var (
	severityValues          = setOf(SeverityCritical, SeverityHigh, SeverityMedium, SeverityLow, SeverityInfo)
	constructValues         = setOf("instruction", "skill", "agent", "subagent", "mcp-server", "plugin", "hook")
	instructionFormatValues = setOf("claude-md", "agents-md", "copilot-instructions", copilotScopedFormat, "copilot-agent")
	matchKindValues         = setOf(matchExact, matchDirectoryPrefix)
	edgeTypeValues          = setOf("hard-import", "soft-reference", "glob-binding")
	// malformedReasonValues leaves out the TypeScript doctor's hard-link, since Phase 1 does not detect hard links.
	malformedReasonValues = setOf("missing-target", "path-traversal", "home", "absolute", "symlink-outside",
		"not-regular", "not-text", "too-large", "unreadable", "too-deep", "already-read", "glued", "in-html")
)

// copilotScopedFormat is the format of the instruction files that Copilot applies to the files applyTo names.
const copilotScopedFormat = "copilot-scoped"

const (
	matchExact           = "exact"
	matchDirectoryPrefix = "directory-prefix"
	// appliesToAllHarnesses is the applies_to_harness value of a rule that runs whichever harnesses are in use.
	appliesToAllHarnesses = "all"
)

func setOf[T ~string](values ...T) map[T]bool {
	set := make(map[T]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

// isKebabName accepts lower-case letters and digits in groups joined by single hyphens.
func isKebabName(name string) bool {
	if name == "" || strings.HasPrefix(name, "-") || strings.HasSuffix(name, "-") || strings.Contains(name, "--") {
		return false
	}
	return strings.Trim(name, "abcdefghijklmnopqrstuvwxyz0123456789-") == ""
}

// isRepoPath accepts a repo-relative path as reports spell it: "/"-separated, with no leading or trailing "/", no
// empty, "." or ".." segment, and no "\" (DR-4).
func isRepoPath(p string) bool {
	return p != "." && fs.ValidPath(p) && !strings.Contains(p, `\`)
}

// isRepoPathOrDirectory also accepts a repo path with one trailing "/", which names a directory.
func isRepoPathOrDirectory(p string) bool {
	return isRepoPath(strings.TrimSuffix(p, "/"))
}

// isPathSegment accepts one name that a path could hold between separators.
func isPathSegment(name string) bool {
	return isRepoPath(name) && !strings.Contains(name, "/")
}

func isDecimal(field string) bool {
	return field != "" && strings.Trim(field, "0123456789") == ""
}

func isBlank(text string) bool {
	return strings.TrimSpace(text) == ""
}
