//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAProjectRootWhoseNativePackageLeavesTheRepositoryIsRefused(t *testing.T) {
	_, repo, outside := containmentFixture(t)
	if err := os.WriteFile(filepath.Join(repo, "package.json"), []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	native := nativePackageDirNextTo(filepath.Join(repo, "node_modules", "typescript"))
	if err := os.MkdirAll(filepath.Dir(native), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, native); err != nil {
		t.Fatal(err)
	}

	got := resolveProjectRoot(repo, ".")

	if got.leavesRepository == "" || !got.unreadable {
		t.Errorf("a native package that is a link out = %+v, want it refused", got)
	}
}

func TestAProjectRootWithNoLinkOutIsReadAsBefore(t *testing.T) {
	_, repo, _ := containmentFixture(t)
	if err := os.WriteFile(filepath.Join(repo, "package.json"), []byte(`{"devDependencies":{"typescript":"5.9.3"}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	got := resolveProjectRoot(repo, ".")

	if got.leavesRepository != "" || got.unreadable || got.declaration != "5.9.3" {
		t.Errorf("a root with no link out = %+v, want it read, declaring 5.9.3", got)
	}
}
