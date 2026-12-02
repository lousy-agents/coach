package projectmodel

import (
	"path"
)

func coveringConfig(configPath string, text []byte, paths []string, referenced bool) namedBuildConfig {
	if !configCoversAll(configPath, text, paths) {
		return namedBuildConfig{}
	}
	return namedBuildConfig{
		path:       configPath,
		referenced: referenced,
		excluded:   configExcludesAll(configPath, string(text), paths),
	}
}

// configCoversAll reports whether the config at configPath, which lists files of its own, reaches every path: an include
// entry is a pattern, a files entry is a literal path that the config reaches exactly, and a config with neither include
// nor files reaches everything beneath its directory.
func configCoversAll(configPath string, text []byte, paths []string) bool {
	if _, solution := solutionReferences(string(text)); solution || len(paths) == 0 || inheritsPatterns(string(text)) {
		return false
	}
	dir := path.Dir(configPath)
	listed := listedFilePaths(dir, string(text))
	patterns := includePatternsOf(string(text))
	for _, p := range paths {
		if listed[p] {
			continue
		}
		rel, ok := relativeToDir(dir, p)
		if !ok || !anyIncludeMatches(patterns, rel) {
			return false
		}
	}
	return true
}

// inheritsPatterns reports whether a config with extends leaves some of its include, files or exclude to its base. The
// text does not say what the base holds, so such a config's coverage is unknown and it covers nothing.
func inheritsPatterns(text string) bool {
	if !configExtends.MatchString(text) {
		return false
	}
	return !configExclude.MatchString(text) || !(configInclude.MatchString(text) || configFiles.MatchString(text))
}
