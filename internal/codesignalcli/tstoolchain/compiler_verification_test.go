//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAnInstallOfThePublishedPackageMatchesTheTable(t *testing.T) {
	compilerDir := genuineCompilerOrSkip(t)

	nativeDir, verified := verifyPublishedCompilerForTest(compilerDir, NewestSupportedTypescriptVersion())

	if !verified {
		t.Fatal("the installed compiler of js/semantics does not match the table: the digest of a directory and of a tarball disagree, or the table is out of date")
	}
	if nativeDir == "" {
		t.Error("the native package directory is not returned")
	}
}

func TestAVersionThatIsNotInTheTableNeverMatches(t *testing.T) {
	compilerDir := genuineCompilerOrSkip(t)

	if _, verified := verifyPublishedCompilerForTest(compilerDir, "7.0.99"); verified {
		t.Error("a version with no published digest matched")
	}
}

func TestAPackageManagersShimInsideTheCompilerIsLeftOutOfTheComparison(t *testing.T) {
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
	shims := filepath.Join(copyDir, "node_modules", ".bin")
	if err := os.MkdirAll(shims, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shims, "tsc"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if _, verified := verifyPublishedCompilerForTest(copyDir, NewestSupportedTypescriptVersion()); !verified {
		t.Error("pnpm's own shim for tsc made the published package not match")
	}
}
