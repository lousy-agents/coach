package sourcescope

import (
	"path"
	"strings"
)

// IsTestOnlyPath is whether a repository-relative path is a source this package labels test_only: a Go _test.go file,
// or a TypeScript or TSX file that names a test (isTypeScriptTestPath). It is the single classifier the project
// analysis is handed, so a file it calls a test is not read as a skipped first-party source there.
func IsTestOnlyPath(filePath string) bool {
	switch path.Ext(filePath) {
	case ".go":
		return strings.HasSuffix(filePath, "_test.go")
	case ".ts", ".tsx", ".mts", ".cts":
		return isTypeScriptTestPath(filePath)
	default:
		return false
	}
}
