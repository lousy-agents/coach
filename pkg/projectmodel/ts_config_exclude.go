package projectmodel

import (
	"path"
)

// configExcludesAll reports whether the config's exclude patterns leave out every path.
func configExcludesAll(configPath, text string, paths []string) bool {
	match := configExclude.FindStringSubmatch(text)
	if match == nil || len(paths) == 0 {
		return false
	}
	patterns := quotedValues(match[1])
	dir := path.Dir(configPath)
	for _, p := range paths {
		rel, ok := relativeToDir(dir, p)
		if !ok || !anyIncludeMatches(patterns, rel) {
			return false
		}
	}
	return true
}
