package projectmodel

import (
	"path"
	"strings"
)

// withListedJavaScriptCounts adds one listed_<extension>_files count per extension for the files a project lists, and one
// imported_<extension>_files count for the files an import reached, each summed over the roots. A key nothing earns is
// absent, and nothing counted returns counts as it came.
func withListedJavaScriptCounts(counts map[string]int, scopes []RootScope) map[string]int {
	perKey := map[string]int{}
	for p := range distinctPaths(scopes, func(scope RootScope) []string { return scope.ListedJavaScriptPaths }) {
		perKey[javaScriptCountKey("listed", path.Ext(p))]++
	}
	for p := range distinctPaths(scopes, func(scope RootScope) []string { return scope.ImportedJavaScriptPaths }) {
		perKey[javaScriptCountKey("imported", path.Ext(p))]++
	}
	if len(perKey) == 0 {
		return counts
	}
	merged := make(map[string]int, len(counts)+len(perKey))
	for k, v := range counts {
		merged[k] = v
	}
	for k, v := range perKey {
		merged[k] = v
	}
	return merged
}

// distinctPaths is each path the pick returns once. A file under nested roots is named by the project of each root that holds
// it, and is still one file.
func distinctPaths(scopes []RootScope, pick func(RootScope) []string) map[string]bool {
	distinct := map[string]bool{}
	for _, scope := range scopes {
		for _, p := range pick(scope) {
			distinct[p] = true
		}
	}
	return distinct
}

func javaScriptCountKey(how, extension string) string {
	return how + "_" + strings.TrimPrefix(extension, ".") + "_files"
}
