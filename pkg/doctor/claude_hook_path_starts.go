package doctor

import (
	"slices"
	"strings"
)

// startsAtRoot reports whether a path that follows before starts at the repository's root: before ends where a path can
// start, at "./", or at a variable or command that gives the root, as $CLAUDE_PROJECT_DIR does and those in elsewhere do not.
func startsAtRoot(before string) bool {
	folder := trimHere(before)
	if name, start, isVariable := variableAtEnd(folder); isVariable {
		return (start == 0 || strings.IndexByte(shellMarks+"=", folder[start-1]) >= 0) && !slices.Contains(elsewhere, name)
	}
	start := strings.LastIndexAny(folder, shellMarks+"/=") + 1
	if folder = folder[start:]; start > 0 && before[start-1] == '/' {
		return false
	}
	if strings.HasPrefix(folder, "$") {
		return !slices.Contains(elsewhere, folder[1:])
	}
	return folder == "" || folder == "."
}

// elsewhere are the variables that give a folder other than the repository's root: the person's own, and a plugin's.
var elsewhere = []string{"HOME", "USERPROFILE", "CLAUDE_PLUGIN_ROOT", "CLAUDE_PLUGIN_DATA"}

// trimHere returns before without what adds nothing at its end, slashes and "/.", nor the quote there.
func trimHere(before string) string {
	for {
		folder := strings.TrimSuffix(strings.TrimRight(before, "/"), `"`)
		if !strings.HasSuffix(folder, "/.") {
			return folder
		}
		before = folder[:len(folder)-1]
	}
}
