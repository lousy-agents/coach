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

// includeSpecGlob is the glob the project analysis reads an include spec as. A last component with no "*", "?" or
// extension names a directory, which it expands to <spec>/**/*; the config's own directory, written "." or "./", is every
// file. A component that starts with a dot is a directory whatever follows, so ".config" and ".config.d" are directories
// and "pkg.v2" is a file name. The tsc command line reads every one of these as a file name and finds no inputs; source
// scope follows the project analysis, because it may never label a file that analysis lists as anything but production.
func includeSpecGlob(spec string) string {
	normalized := normalizeTSConfigSpec(spec)
	if normalized == "" {
		return "**/*"
	}
	if namesAFile(path.Base(normalized)) {
		return normalized
	}
	return normalized + "/**/*"
}

func namesAFile(lastComponent string) bool {
	return strings.ContainsAny(lastComponent, "*?") || (!strings.HasPrefix(lastComponent, ".") && strings.Contains(lastComponent, "."))
}

// matchesAnyFileSpec compares literally: tsc reads a files entry as a path, so one holding "*" or "?" names no file
// (TS6053) and one naming a directory selects nothing.
func matchesAnyFileSpec(filePath string, specs []string) bool {
	for _, spec := range specs {
		if normalizeTSConfigSpec(spec) == filePath {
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
