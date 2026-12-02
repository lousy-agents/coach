//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheNativePackageBesideWhatTheCompilerLinkResolvesToIsCheckedToo(t *testing.T) {
	_, repo, outside := containmentFixture(t)
	store := filepath.Join(repo, "store", "typescript")
	if err := os.MkdirAll(store, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(filepath.Dir(store), "@typescript"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, nativePackageDirNextTo(store)); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(store, filepath.Join(repo, "node_modules", "typescript")); err != nil {
		t.Fatal(err)
	}

	if got := compilerLeavingRepository(repo, repo); got == "" {
		t.Fatalf("compilerLeavingRepository = %q, want the native package that leads outside named", got)
	}
}

func TestARepositoryThatDoesNotResolveHasNoCompilerTrusted(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone")

	if got := compilerLeavingRepository(missing, missing); got == "" {
		t.Fatal("compilerLeavingRepository = \"\", want the unresolvable repository refused")
	}
}
