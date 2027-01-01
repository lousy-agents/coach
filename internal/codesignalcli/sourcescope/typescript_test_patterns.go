package sourcescope

import (
	"path"
	"strings"
)

// isTypeScriptTest reports whether a TypeScript or TSX path is a test: the fixed convention (isTypeScriptTestPath), or a pattern the policy
// declares in addition (typescript_test_patterns). A pattern with no / matches the file name at any depth; one with a /
// matches the whole repository-relative path, so e2e/** names a directory at the root and **/e2e/** one at any depth.
func isTypeScriptTest(filePath string, extra []string) bool {
	if isTypeScriptTestPath(filePath) {
		return true
	}
	name := path.Base(filePath)
	for _, pattern := range extra {
		subject := filePath
		if !strings.Contains(pattern, "/") {
			subject = name
		}
		if globMatch(pattern, subject) {
			return true
		}
	}
	return false
}

// isTypeScriptTestPath reports whether a repository-relative TypeScript or TSX path names a test by convention:
// a *.test, *.spec or *.cy (Cypress) file with a ts, tsx, mts or cts extension, or any file under a __tests__ or __mocks__ directory.
// A segment counts only when a runner selects it by default, so *.e2e.ts, *.stories.ts and *.bench.ts stay first-party source.
// It holds whatever the tsconfig selects, because a tsconfig is a compilation boundary and says nothing about which files are tests.
func isTypeScriptTestPath(filePath string) bool {
	name := path.Base(filePath)
	for _, runner := range []string{"test", "spec", "cy"} {
		for _, extension := range []string{"ts", "tsx", "mts", "cts"} {
			if strings.HasSuffix(name, "."+runner+"."+extension) {
				return true
			}
		}
	}
	directories := strings.Split(path.Dir(filePath), "/")
	for _, directory := range directories {
		if directory == "__tests__" || directory == "__mocks__" {
			return true
		}
	}
	return false
}
