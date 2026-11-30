package codesignalcli

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// UnreadableSource is a changed source or configuration file the working tree held and the scan could not read, with the
// cause in the words a reader sees.
type UnreadableSource struct {
	Path  string
	Cause string
}

// maxUnreadableNamed bounds how many unreadable files project_roots_empty names; worktree_changes_not_analyzed names them all.
const maxUnreadableNamed = 5

// unreadableUnder is the unreadable files that match and lie under one of the roots, in path order.
func unreadableUnder(unreadable []UnreadableSource, roots []string, matches func(name string) bool) []UnreadableSource {
	var under []UnreadableSource
	for _, source := range unreadable {
		if matches(source.Path) && underAnyRoot(path.Clean(source.Path), cleanRoots(roots)) {
			under = append(under, source)
		}
	}
	slices.SortFunc(under, func(a, b UnreadableSource) int { return strings.Compare(a.Path, b.Path) })
	return under
}

// splitUnreadableBySkippedDirectory separates the files the Go tool would read if they could be read from those under a
// directory it never walks into: making the second kind readable would not get it read, so it is not the cause.
func splitUnreadableBySkippedDirectory(unreadable []UnreadableSource) (wouldBeRead, skipped []UnreadableSource) {
	for _, source := range unreadable {
		if underSkippedDirectory(source.Path) {
			skipped = append(skipped, source)
		} else {
			wouldBeRead = append(wouldBeRead, source)
		}
	}
	return wouldBeRead, skipped
}

func isGoSource(name string) bool { return strings.HasSuffix(name, ".go") }

func isTSConfig(name string) bool { return path.Base(name) == "tsconfig.json" }

func cleanRoots(roots []string) []string {
	cleaned := make([]string, len(roots))
	for i, root := range roots {
		cleaned[i] = path.Clean(root)
	}
	return cleaned
}

// unreadableList names the first files with their causes and counts the rest.
func unreadableList(unreadable []UnreadableSource) string {
	named := make([]string, 0, maxUnreadableNamed)
	for _, source := range unreadable[:min(len(unreadable), maxUnreadableNamed)] {
		named = append(named, fmt.Sprintf("%s (%s)", source.Path, source.Cause))
	}
	list := strings.Join(named, ", ")
	if more := len(unreadable) - len(named); more > 0 {
		list += fmt.Sprintf(", and %d more", more)
	}
	return list
}
