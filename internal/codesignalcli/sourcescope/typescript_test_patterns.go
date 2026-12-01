package sourcescope

import (
	"path"
	"strings"
)

// isTypeScriptTestPath reports whether a repository-relative TypeScript or TSX path names a test by convention:
// a *.test.ts(x|mts|cts) or *.spec.ts(x|mts|cts) file, or any file under a __tests__ or __mocks__ directory. It holds whatever the
// tsconfig selects, because a tsconfig is a compilation boundary and says nothing about which files are tests.
func isTypeScriptTestPath(filePath string) bool {
	name := path.Base(filePath)
	for _, suffix := range []string{".test.ts", ".test.tsx", ".test.mts", ".test.cts", ".spec.ts", ".spec.tsx", ".spec.mts", ".spec.cts"} {
		if strings.HasSuffix(name, suffix) {
			return true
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
