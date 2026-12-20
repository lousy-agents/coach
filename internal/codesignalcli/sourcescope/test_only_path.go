package sourcescope

import (
	"path"
	"strings"
)

// IsTestOnlyPath reports whether a repository-relative path is labelled test_only by its name.
//
// A Go file under testdata is labelled test_only too (isGoTestOnlyPath) and is left out of this answer on purpose: the
// Go project analysis prunes testdata itself, so the answer would change nothing there, and the only consumer it would
// change is the authoring preview, which would then stop listing Go files under testdata. That is a separate decision
// from labelling them in the scan (#1080).
func IsTestOnlyPath(filePath string) bool {
	return NewTestOnlyPath(nil)(filePath)
}

// NewTestOnlyPath is IsTestOnlyPath with the extra TypeScript test patterns a policy declares.
func NewTestOnlyPath(typeScriptTestPatterns []string) func(filePath string) bool {
	return func(filePath string) bool { return isTestOnlyPath(filePath, typeScriptTestPatterns) }
}

func isTestOnlyPath(filePath string, typeScriptTestPatterns []string) bool {
	switch path.Ext(filePath) {
	case ".go":
		return strings.HasSuffix(filePath, "_test.go")
	case ".ts", ".tsx", ".mts", ".cts":
		return isTypeScriptTest(filePath, typeScriptTestPatterns)
	default:
		return false
	}
}
