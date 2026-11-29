package sourcescope

import (
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

var compiledGlobs sync.Map

func globMatch(pattern, path string) bool {
	return compileGlob(pattern).MatchString(filepath.ToSlash(path))
}

// compileGlob compiles each pattern once: a tsconfig is matched against every file of a repository.
func compileGlob(pattern string) *regexp.Regexp {
	if compiled, ok := compiledGlobs.Load(pattern); ok {
		return compiled.(*regexp.Regexp)
	}
	compiled := regexp.MustCompile(globExpression(pattern))
	compiledGlobs.Store(pattern, compiled)
	return compiled
}

func globExpression(pattern string) string {
	var expression strings.Builder
	expression.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		switch pattern[i] {
		case '*':
			i = writeGlobStar(&expression, pattern, i)
		case '?':
			expression.WriteString("[^/]")
		default:
			expression.WriteString(regexp.QuoteMeta(string(pattern[i])))
		}
	}
	expression.WriteString("$")
	return expression.String()
}

func writeGlobStar(expression *strings.Builder, pattern string, i int) int {
	if i+1 < len(pattern) && pattern[i+1] == '*' {
		i++
		if i+1 < len(pattern) && pattern[i+1] == '/' {
			i++
			expression.WriteString("(?:.*/)?")
			return i
		}
		expression.WriteString(".*")
		return i
	}
	expression.WriteString("[^/]*")
	return i
}
