package sourcescope

import (
	"path"
	"strings"
)

// isTypeScriptTestPath reports whether a repository-relative TypeScript path names a test by convention: a runner
// segment (test, spec, or cy for Cypress) before the TypeScript extension, or any file under __tests__ or __mocks__.
// A segment counts only when a runner selects it by default, so *.e2e.ts, *.stories.ts and *.bench.ts stay first-party
// source. A tsconfig is a compilation boundary and says nothing about which files are tests.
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
