//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestACompilerThatHasAFileAddedDoesNotMatch(t *testing.T) {
	compilerDir := genuineCompilerOrSkip(t)
	copyDir := t.TempDir()
	if err := os.CopyFS(copyDir, os.DirFS(compilerDir)); err != nil {
		t.Fatal(err)
	}
	native := nativePackageDirNextTo(compilerDir)
	nativeCopy := nativePackageDirNextTo(copyDir)
	if err := os.MkdirAll(filepath.Dir(nativeCopy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(nativeCopy, os.DirFS(native)); err != nil {
		t.Fatal(err)
	}
	if _, verified := verifyPublishedCompilerForTest(copyDir, NewestSupportedTypescriptVersion()); !verified {
		t.Fatal("a plain copy of the published package does not match: the control is wrong")
	}
	if err := os.WriteFile(filepath.Join(copyDir, "extra.js"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, verified := verifyPublishedCompilerForTest(copyDir, NewestSupportedTypescriptVersion()); verified {
		t.Error("a compiler with a file added matched")
	}
}

func TestANativePackageThatHasAFileAddedDoesNotMatchWhateverTheCompilerIs(t *testing.T) {
	compilerDir := genuineCompilerOrSkip(t)
	copyDir := t.TempDir()
	if err := os.CopyFS(copyDir, os.DirFS(compilerDir)); err != nil {
		t.Fatal(err)
	}
	nativeCopy := nativePackageDirNextTo(copyDir)
	if err := os.MkdirAll(filepath.Dir(nativeCopy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(nativeCopy, os.DirFS(nativePackageDirNextTo(compilerDir))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nativeCopy, "extra"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, verified := verifyPublishedCompilerForTest(copyDir, NewestSupportedTypescriptVersion()); verified {
		t.Error("a native package with a file added matched")
	}
}
