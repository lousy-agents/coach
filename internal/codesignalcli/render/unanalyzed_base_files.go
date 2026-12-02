package render

import "fmt"

// pathsByKind is the paths of the diagnostics of each kind, a path once.
type pathsByKind map[string]map[string]bool

func (byKind pathsByKind) add(kind, path string) {
	if byKind[kind] == nil {
		byKind[kind] = map[string]bool{}
	}
	byKind[kind][path] = true
}

// union is the paths of kind on both sides of a diff, for a kind that says the same of a file on either.
func (byKind pathsByKind) union(other pathsByKind, kind string) map[string]bool {
	merged := map[string]bool{}
	for path := range byKind[kind] {
		merged[path] = true
	}
	for path := range other[kind] {
		merged[path] = true
	}
	return merged
}

// baseUnanalyzed is the files whose base revision, and not the head, could not be analysed whole. Each says a fact about
// the base: when a change fixes a syntax error, the head file parses, so it cannot be worded as one that was analysed
// only in part.
type baseUnanalyzed struct {
	empty    []string
	binary   []string
	tooLarge []string
	syntax   []string
}

func classifyBase(base pathsByKind) baseUnanalyzed {
	return baseUnanalyzed{
		empty:    sortedPaths(base["empty_content"]),
		binary:   sortedPaths(base["binary_content"]),
		tooLarge: sortedPaths(base["file_too_large"]),
		syntax:   sortedPaths(base["syntax_errors"]),
	}
}

func (base baseUnanalyzed) causes() []string {
	var causes []string
	causes = appendBaseKind(causes, base.empty, "was empty", "were empty")
	causes = appendBaseKind(causes, base.binary, "was binary", "were binary")
	causes = appendBaseKind(causes, base.tooLarge, "was too large to analyze", "were too large to analyze")
	causes = appendBaseKind(causes, base.syntax, "had a syntax error", "had a syntax error")
	return causes
}

func appendBaseKind(causes, paths []string, one, many string) []string {
	switch len(paths) {
	case 0:
		return causes
	case 1:
		return append(causes, fmt.Sprintf("the base revision of 1 file %s (%s)", one, terminalList(paths, "")))
	}
	return append(causes, fmt.Sprintf("the base revision of %d files %s (%s)", len(paths), many, namedPaths(paths)))
}
