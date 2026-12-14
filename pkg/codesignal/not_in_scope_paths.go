package codesignal

import (
	"path"
	"strings"
)

const diagKindUnsupportedLanguage = "unsupported_language"

// unreadSourceExtensions are the extensions of source code in a language Coach does not analyse. A changed path with one of
// them is source Coach should have read, so it qualifies the verdict as incomplete; any other unsupported path
// (documentation, configuration, assets) is not in scope. JavaScript is absent on purpose: a listed JavaScript file is
// accounted for by its own diagnostics.
var unreadSourceExtensions = map[string]bool{
	".py": true, ".pyi": true, ".rb": true, ".java": true, ".kt": true, ".kts": true, ".scala": true, ".rs": true,
	".c": true, ".h": true, ".cc": true, ".cpp": true, ".cxx": true, ".hpp": true, ".cs": true, ".php": true,
	".swift": true, ".m": true, ".mm": true, ".dart": true, ".ex": true, ".exs": true, ".erl": true, ".hs": true,
	".lua": true, ".pl": true, ".r": true, ".jl": true, ".clj": true, ".zig": true, ".vue": true, ".svelte": true,
}

// IsUnreadSourcePath reports whether p names source code in a language Coach does not analyse.
func IsUnreadSourcePath(p string) bool {
	return unreadSourceExtensions[strings.ToLower(path.Ext(p))]
}

// NotInScopePathCount counts the changed paths whose only diagnostic is an unsupported language and that are not source code:
// nothing Coach should have analysed was skipped, so they never make a verdict incomplete.
func NotInScopePathCount(report *Report) int {
	onlyNotInScope := map[string]bool{}
	for _, d := range report.Diagnostics {
		if d.Path == "" {
			continue
		}
		if seen, ok := onlyNotInScope[d.Path]; ok && !seen {
			continue
		}
		onlyNotInScope[d.Path] = d.Kind == diagKindUnsupportedLanguage && !IsUnreadSourcePath(d.Path)
	}
	count := 0
	for _, only := range onlyNotInScope {
		if only {
			count++
		}
	}
	return count
}

// UnanalyzedSourceCount is the changed paths Coach should have analysed and did not.
func UnanalyzedSourceCount(report *Report) int {
	return report.Summary.FilesUnanalyzed - NotInScopePathCount(report)
}
