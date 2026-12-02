package projectmodel

import (
	"path"
	"strings"
)

// configExcludesAll reports whether the config's exclude patterns leave out every path. A path that the config's own files
// names is never left out by exclude, since tsc does not apply exclude to files.
func configExcludesAll(configPath, text string, paths []string) bool {
	match := configExclude.FindStringSubmatch(text)
	if match == nil || len(paths) == 0 {
		return false
	}
	patterns := quotedValues(match[1])
	dir := path.Dir(configPath)
	listed := listedFilePaths(dir, text)
	for _, p := range paths {
		rel, ok := relativeToDir(dir, p)
		if listed[p] || !ok || !anyIncludeMatches(patterns, rel) {
			return false
		}
	}
	return true
}

// listedFilePaths are the repository paths of the config's files entries. tsc reads each entry as a literal path, relative
// to the config's directory, so a glob or a directory names no file here.
func listedFilePaths(dir, text string) map[string]bool {
	listed := map[string]bool{}
	match := configFiles.FindStringSubmatch(text)
	if match == nil {
		return listed
	}
	for _, entry := range quotedValues(match[1]) {
		listed[path.Join(dir, strings.ReplaceAll(entry, `\`, "/"))] = true
	}
	return listed
}
