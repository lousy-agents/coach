package sourcescope

import (
	"path"
	"strings"
)

// isGoTestOnlyPath is whether a Go file is a test or a fixture: a _test.go file, or any file under a directory named
// testdata, which the Go tool and the project analysis both leave out. TypeScript has no such convention, and a
// repository may keep real code under a directory of that name, so only Go reads the directory this way.
func isGoTestOnlyPath(filePath string) bool {
	return strings.HasSuffix(filePath, "_test.go") || isUnderTestdata(filePath)
}

func isUnderTestdata(filePath string) bool {
	for _, directory := range strings.Split(path.Dir(filePath), "/") {
		if directory == "testdata" {
			return true
		}
	}
	return false
}
