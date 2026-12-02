//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func genuineCompilerOrSkip(t *testing.T) (compilerDir string) {
	t.Helper()
	compilerDir = filepath.Join("..", "..", "..", "js", "semantics", "node_modules", "typescript")
	if _, err := os.Stat(filepath.Join(compilerDir, "package.json")); err != nil {
		t.Skip("js/semantics has no installed compiler")
	}
	real, err := filepath.EvalSymlinks(compilerDir)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

// verifyPublishedCompilerForTest is the check against the packages npm publishes, of the compiler at compilerDir and the platform
// package beside it, and that package's directory.
func verifyPublishedCompilerForTest(compilerDir, version string) (string, bool) {
	nativeDir := nativePackageDirNextTo(compilerDir)
	return nativeDir, verifiedAgainst(PublishedDigests, compilerDir, nativeDir, version)
}
