package sourcescope

import (
	"path"
	"slices"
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

// includeSpecGlobs are the globs the project analysis reads an include spec as. A last component with no "*", "?" or
// extension names a directory, which it expands to <spec>/**/*; the config's own directory, written "." or "./", is every
// file. A component that starts with a dot is matched both as a file and as a directory, whatever follows its dot, so
// ".config" and ".config.d" select their files and ".eslintrc.ts" selects itself. A wildcard there also takes the
// characters after it up to a further extension (".c?" selects ".cd.ts" and ".c.ts"), and every file and directory whose
// name starts as the pattern does up to the wildcard (".c?" selects ".cdx/e.ts"), as the project analysis lists them. Any other component
// holding a "." is a file name ("pkg.v2"). The tsc command line reads a dot-leading component as a file name only, and
// finds no inputs for a directory; source scope follows the project analysis, because it may never label a file that
// analysis lists as anything but production.
func includeSpecGlobs(spec string) []string {
	normalized := normalizeTSConfigSpec(spec)
	last := path.Base(normalized)
	switch {
	case normalized == "":
		return []string{"**/*"}
	case strings.HasPrefix(last, ".") && strings.ContainsAny(last, "*?"):
		prefix := normalized[:len(normalized)-len(last)] + last[:strings.IndexAny(last, "*?")] + "*"
		return []string{normalized, normalized + "*", normalized + "/**/*", prefix, prefix + "/**/*"}
	case strings.HasPrefix(last, "."):
		return []string{normalized, normalized + "/**/*"}
	case strings.ContainsAny(last, "*?."):
		return []string{normalized}
	default:
		return []string{normalized + "/**/*"}
	}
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
		if slices.ContainsFunc(includeSpecGlobs(spec), func(glob string) bool { return globMatch(glob, filePath) }) {
			return true
		}
	}
	return false
}
