package sourcescope

import (
	"path"
	"strings"
)

// normalizeTSConfigSpec resolves a spec the way tsc does against the directory of its config: "./src", "src/",
// "src//sub", "src/./sub" and "lib/../src" name the same paths as "src", "src", "src/sub", "src/sub" and "src". The
// config's own directory, written "." or "./", normalizes to the empty spec.
func normalizeTSConfigSpec(spec string) string {
	if cleaned := path.Clean(spec); cleaned != "." {
		return cleaned
	}
	return ""
}

// includeSpecGlob is the glob tsc reads an include spec as. A last component with no ".", "*" or "?" names a
// directory, which tsc expands to <spec>/**/*; the config's own directory, written "." or "./", is every file.
func includeSpecGlob(spec string) string {
	normalized := normalizeTSConfigSpec(spec)
	if normalized == "" {
		return "**/*"
	}
	if strings.ContainsAny(path.Base(normalized), ".*?") {
		return normalized
	}
	return normalized + "/**/*"
}

func matchesAnyFileSpec(filePath string, specs []string) bool {
	for _, spec := range specs {
		if globMatch(normalizeTSConfigSpec(spec), filePath) {
			return true
		}
	}
	return false
}

func matchesAnyIncludeSpec(filePath string, specs []string) bool {
	for _, spec := range specs {
		if globMatch(includeSpecGlob(spec), filePath) {
			return true
		}
	}
	return false
}
