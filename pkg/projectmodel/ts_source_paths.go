package projectmodel

import "strings"

func isTypeScriptSource(p string) bool {
	return strings.HasSuffix(p, ".ts") || strings.HasSuffix(p, ".tsx")
}

func withinRoot(root, p string) bool {
	return root == "." || root == "" || p == root || strings.HasPrefix(p, strings.TrimSuffix(root, "/")+"/")
}

// underDotDirectory mirrors the sidecar's own rule that a source under a dot-prefixed directory is not unlisted
// (js/semantics/src/project-sidecar/analyze-roots.ts isDefaultIncluded), so a test file there is not counted as seen
// either. The sidecar never collects node_modules. No other directory is excluded: each language keeps the exclusion
// set it has, and the test classifier decides before any of them.
func underDotDirectory(p string) bool {
	for _, segment := range strings.Split(p, "/") {
		if strings.HasPrefix(segment, ".") {
			return true
		}
	}
	return false
}
