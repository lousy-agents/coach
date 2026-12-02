//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAProjectRootIsRefusedWhenItsRootOrItsCompilerLeavesTheRepository(t *testing.T) {
	_, repo, outside := containmentFixture(t)
	manifest := []byte(`{"devDependencies":{"typescript":"5.9.3"}}`)
	for _, dir := range []string{outside, repo} {
		if err := os.WriteFile(filepath.Join(dir, "package.json"), manifest, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(repo, "app")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(repo, "node_modules", "typescript")); err != nil {
		t.Fatal(err)
	}

	byRoot := resolveProjectRoot(repo, "app")
	byCompiler := resolveProjectRoot(repo, ".")

	if byRoot.leavesRepository != "app" || byRoot.declaration != "" || !byRoot.unreadable {
		t.Errorf("a root that is a link out = %+v, want it refused as app with nothing read", byRoot)
	}
	if byCompiler.leavesRepository != "node_modules/typescript" || byCompiler.declaration != "" || !byCompiler.unreadable {
		t.Errorf("a compiler that is a link out = %+v, want it refused as node_modules/typescript with nothing read", byCompiler)
	}
}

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
