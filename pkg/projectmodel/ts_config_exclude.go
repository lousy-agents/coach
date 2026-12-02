package projectmodel

import "path"

// configExcludesAll reports whether the config's exclude patterns leave out every path. A file that the config's own files
// lists is never left out by exclude, since tsc does not apply exclude to files.
func configExcludesAll(configPath, text string, paths []string) bool {
	match := configExclude.FindStringSubmatch(text)
	if match == nil || len(paths) == 0 {
		return false
	}
	patterns := quotedValues(match[1])
	listed := filesEntries(text)
	dir := path.Dir(configPath)
	for _, p := range paths {
		rel, ok := relativeToDir(dir, p)
		if !ok || !anyIncludeMatches(patterns, rel) || anyIncludeMatches(listed, rel) {
			return false
		}
	}
	return true
}

// filesEntries are the config's own files entries, which tsc lists whatever its exclude says.
func filesEntries(text string) []string {
	match := configFiles.FindStringSubmatch(text)
	if match == nil {
		return nil
	}
	return quotedValues(match[1])
}
