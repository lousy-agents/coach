package codesignal

import (
	"path"
	"sort"
	"strings"
)

const diagKindUnsupportedLanguage = "unsupported_language"

// unreadSourceExtensions are the extensions of source code in a language Coach does not analyse. A changed path with one of
// them is source Coach should have read, so it qualifies the verdict as incomplete; any other unsupported path
// (documentation, configuration, assets) is not in scope. The list is best-effort, not exhaustive: a source extension
// missing from it reads as not in scope and never fails --fail-on-incomplete-coverage. JavaScript is absent on purpose:
// a listed JavaScript file is accounted for by its own diagnostics.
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

// unreadFileKinds are the diagnostics that say a source file in a language Coach analyses was changed and could not be
// read. Every other path-bearing diagnostic (continuity_not_determined, unsupported_change_type, project edges)
// describes what the scan understood and does not say source went unread.
var unreadFileKinds = map[string]bool{"empty_content": true, "file_too_large": true, "analysis_failed": true, "unsupported_change_type": true}

// emptyIsValidModuleExtensions are the extensions where zero bytes is a valid module with nothing to analyse, which
// the project model also accepts; an empty Go file has no package clause and stays unread.
var emptyIsValidModuleExtensions = map[string]bool{
	".ts": true, ".tsx": true, ".mts": true, ".cts": true, ".js": true, ".jsx": true, ".mjs": true, ".cjs": true,
}

func countsAsUnreadSource(d Diagnostic) bool {
	if d.Path == "" {
		return false
	}
	if d.Kind == "empty_content" && emptyIsValidModuleExtensions[strings.ToLower(path.Ext(d.Path))] {
		return false
	}
	if d.Kind == diagKindUnsupportedLanguage {
		return IsUnreadSourcePath(d.Path)
	}
	return unreadFileKinds[d.Kind]
}

// UnreadSourcePaths are the changed paths that qualify required coverage, sorted: source in a language Coach does not
// analyse, and source in a language it does that it could not read.
func UnreadSourcePaths(report *Report) []string {
	seen := map[string]bool{}
	var paths []string
	for _, d := range report.Diagnostics {
		if countsAsUnreadSource(d) && !seen[d.Path] {
			seen[d.Path] = true
			paths = append(paths, d.Path)
		}
	}
	sort.Strings(paths)
	return paths
}

// UnanalyzedSourceCount is the changed paths the verdict text counts as not analyzed: every diagnostic path that is not
// in scope for Coach. It is wider than UnreadSourcePaths, which alone decides the exit status.
func UnanalyzedSourceCount(report *Report) int {
	return report.Summary.FilesUnanalyzed - NotInScopePathCount(report)
}
