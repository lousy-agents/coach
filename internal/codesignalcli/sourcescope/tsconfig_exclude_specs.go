package sourcescope

import "path"

// excludeSpecMatches reports whether tsc leaves path out for spec: the spec matches the path itself or one of its
// ancestor directories, at a segment boundary, whatever its last component looks like.
func excludeSpecMatches(spec, filePath string) bool {
	pattern := normalizeTSConfigSpec(spec)
	if pattern == "" {
		return true
	}
	for candidate := filePath; candidate != "." && candidate != "/"; candidate = path.Dir(candidate) {
		if globMatch(pattern, candidate) {
			return true
		}
	}
	return false
}

func matchesAnyExcludeSpec(filePath string, specs []string) bool {
	for _, spec := range specs {
		if excludeSpecMatches(spec, filePath) {
			return true
		}
	}
	return false
}
