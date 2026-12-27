package doctor_test

import (
	"io/fs"
	"path"
	"slices"
	"strings"
	"testing/fstest"
)

// realIn returns where path leads in tree once every link on the way is followed, or "" where they go round.
func realIn(tree fstest.MapFS, name string) string {
	for range 20 {
		followed, isLink := followedOnce(tree, name)
		if !isLink {
			return name
		}
		name = followed
	}
	return ""
}

// followedOnce follows the first link on the way to name.
func followedOnce(tree fstest.MapFS, name string) (followed string, isLink bool) {
	for at := name; at != "."; at = path.Dir(at) {
		if entry, found := tree[at]; found && entry.Mode&fs.ModeSymlink != 0 {
			followed, isLink = path.Join(path.Dir(at), string(entry.Data), strings.TrimPrefix(name, at)), true
		}
	}
	return followed, isLink
}

// isReachedOneWay reports a path of tree that is no link, or one to nothing, and that no link leads to, or to a folder above.
func isReachedOneWay(tree fstest.MapFS, name string) bool {
	for at, entry := range tree {
		if entry.Mode&fs.ModeSymlink == 0 {
			continue
		}
		if at == name && isDeadLink(tree, name) {
			continue
		}
		if real := realIn(tree, at); at == name || real == "." || real == name || strings.HasPrefix(name, real+"/") {
			return false
		}
	}
	return true
}

// hasLinkedCommands reports a link in a folder of commands or skills. Only the whole tree tells that the file it leads to
// is a command too, so a mention of that file may block in a scoped run where a full run warns.
func hasLinkedCommands(tree fstest.MapFS) bool {
	for at, entry := range tree {
		if entry.Mode&fs.ModeSymlink != 0 && (strings.Contains(at, ".claude/commands/") || strings.Contains(at, ".claude/skills/")) {
			return true
		}
	}
	return false
}

// pathsNoLinkChanges returns the files of tree where a scoped run promises what a full run finds, whatever its links.
func pathsNoLinkChanges(tree fstest.MapFS) []string {
	if hasLinkedCommands(tree) {
		return nil
	}
	return slices.DeleteFunc(filesOf(tree), func(path string) bool { return !isReachedOneWay(tree, path) })
}
