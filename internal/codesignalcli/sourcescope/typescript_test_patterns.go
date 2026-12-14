package sourcescope

import (
	"path"
	"strings"
)

// isTypeScriptTestPath reports whether a repository-relative TypeScript or TSX path names a test by convention:
// a file whose runner segment, the one before the TypeScript extension, is test, spec or cy (the defaults of Jest and
// Vitest, Jasmine and Playwright, and Cypress component and end-to-end specs), or any file under a __tests__ or __mocks__ directory. A segment names a test only when a runner
// selects files by it by default: *.e2e.ts is a category, not a runner default, and *.stories.ts and *.bench.ts are not tests,
// so they stay first-party source. It holds whatever the
// tsconfig selects, because a tsconfig is a compilation boundary and says nothing about which files are tests.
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
