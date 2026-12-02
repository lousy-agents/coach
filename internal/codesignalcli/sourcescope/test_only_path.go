package sourcescope

import (
	"path"
	"strings"
)

// IsTestOnlyPath is whether a repository-relative path is a source this package labels test_only by its name: a Go
// _test.go file, or a TypeScript or TSX file that names a test (isTypeScriptTestPath). The project analysis and the
// authoring preview's source list are handed it, so a file it calls a test is not read there as a first-party source.
//
// A Go file under testdata is labelled test_only too (isGoTestOnlyPath) and is left out of this answer on purpose: the
// Go project analysis prunes testdata itself, so the answer would change nothing there, and the only consumer it would
// change is the authoring preview, which would then stop listing Go files under testdata. That is a separate decision
// from labelling them in the scan (#1080).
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
