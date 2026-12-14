package sourcescope

import (
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

type globKey struct {
	pattern      string
	skipsDotDirs bool
}

var compiledGlobs sync.Map

func globMatch(pattern, path string) bool {
	return compileGlob(globKey{pattern: pattern}).MatchString(filepath.ToSlash(path))
}

// includeGlobMatch is globMatch for an include glob: tsc never lets a wildcard take a path component that starts with a
// dot, so "**/*" selects no file under ".config", while a literal ".config/**/*" does.
func includeGlobMatch(pattern, path string) bool {
	return compileGlob(globKey{pattern: pattern, skipsDotDirs: true}).MatchString(filepath.ToSlash(path))
}

// compileGlob compiles each pattern once: a tsconfig is matched against every file of a repository.
func compileGlob(key globKey) *regexp.Regexp {
	if compiled, ok := compiledGlobs.Load(key); ok {
		return compiled.(*regexp.Regexp)
	}
	compiled := regexp.MustCompile(globExpression(key))
	compiledGlobs.Store(key, compiled)
	return compiled
}

func globExpression(key globKey) string {
	pattern := key.pattern
	var expression strings.Builder
	expression.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		startsComponent := i == 0 || pattern[i-1] == '/'
		notDot := key.skipsDotDirs && startsComponent
		switch pattern[i] {
		case '*':
			i = writeGlobStar(&expression, pattern, i, startsComponent, key.skipsDotDirs)
		case '?':
			if notDot {
				expression.WriteString("[^./]")
			} else {
				expression.WriteString("[^/]")
			}
		default:
			expression.WriteString(regexp.QuoteMeta(string(pattern[i])))
		}
	}
	expression.WriteString("$")
	return expression.String()
}

// writeGlobStar writes the "*" at pattern[i] and returns the index of its last character. Only a component that is
// exactly "**" is recursive; inside a longer component the stars are one wildcard, as in tsc's getSubPatternFromSpec. An
// include spec whose last component is "**" selects nothing (TS5010).
func writeGlobStar(expression *strings.Builder, pattern string, i int, startsComponent, skipsDotDirs bool) int {
	if strings.HasPrefix(pattern[i:], "**") && startsComponent {
		end := i + 2
		switch {
		case end < len(pattern) && pattern[end] == '/':
			if skipsDotDirs {
				expression.WriteString(`(?:[^./][^/]*/)*`)
			} else {
				expression.WriteString("(?:.*/)?")
			}
			return end
		case end == len(pattern):
			if skipsDotDirs {
				expression.WriteString(`\b\B`)
			} else {
				expression.WriteString(".*")
			}
			return end - 1
		}
	}
	for i+1 < len(pattern) && pattern[i+1] == '*' {
		i++
	}
	if skipsDotDirs && startsComponent {
		expression.WriteString(`(?:[^./][^/]*)?`)
	} else {
		expression.WriteString("[^/]*")
	}
	return i
}
