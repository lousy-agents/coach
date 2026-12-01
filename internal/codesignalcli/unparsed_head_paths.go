package codesignalcli

import "github.com/lousy-agents/coach/pkg/codesignal"

// unparsedHeadPaths is the paths of the head files whose per-file analysis found a syntax error, in the input's order.
func unparsedHeadPaths(files []codesignal.FileChange) []string {
	var paths []string
	for _, f := range files {
		if f.Head != nil && f.Head.ParseStatus == "syntax_errors" {
			paths = append(paths, f.Path)
		}
	}
	return paths
}
