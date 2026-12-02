//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func containmentFixture(t *testing.T) (repoReal, repo, outside string) {
	t.Helper()
	parent := t.TempDir()
	repo = filepath.Join(parent, "repo")
	outside = filepath.Join(parent, "outside")
	for _, dir := range []string{filepath.Join(repo, "pkg"), filepath.Join(repo, "store"), filepath.Join(outside, "pkg")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range []string{filepath.Join(repo, "pkg", "a.js"), filepath.Join(repo, "store", "b.js"), filepath.Join(outside, "pkg", "a.js")} {
		if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	repoReal, ok := realRepositoryRoot(repo)
	if !ok {
		t.Fatal("the fixture repository does not resolve")
	}
	return repoReal, repo, outside
}

func TestADirectoryWithNoLinkOutOfTheRepositoryLeavesNothing(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	if err := os.Symlink(filepath.Join(repo, "store", "b.js"), filepath.Join(repo, "pkg", "inside.js")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(repo, "gone"), filepath.Join(repo, "pkg", "dangling.js")); err != nil {
		t.Fatal(err)
	}

	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "pkg")); got != "" {
		t.Errorf("linkLeavingRepository = %q, want none for a link that stays inside and one that points nowhere", got)
	}
	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "not-there")); got != "" {
		t.Errorf("linkLeavingRepository(missing) = %q, want none", got)
	}
}

func TestALinkOutOfTheRepositoryIsNamedWhereverItSits(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	if err := os.Symlink(filepath.Join(outside, "pkg", "a.js"), filepath.Join(repo, "pkg", "escape.js")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(repo, "linked-dir")); err != nil {
		t.Fatal(err)
	}

	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "pkg")); got != filepath.Join(repo, "pkg", "escape.js") {
		t.Errorf("a file link out = %q, want pkg/escape.js", got)
	}
	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "linked-dir")); got != filepath.Join(repo, "linked-dir") {
		t.Errorf("a directory link out = %q, want the directory itself", got)
	}
}

func TestARelativeLinkWithDotDotThatLeavesTheRepositoryIsNamed(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	if err := os.Symlink(filepath.Join("..", "..", "outside", "pkg"), filepath.Join(repo, "pkg", "up")); err != nil {
		t.Fatal(err)
	}

	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "pkg")); got != filepath.Join(repo, "pkg", "up") {
		t.Errorf("a .. link out = %q, want pkg/up", got)
	}
}

func TestARepositoryThatDoesNotResolveIsRefused(t *testing.T) {
	if _, ok := realRepositoryRoot(filepath.Join(t.TempDir(), "gone")); ok {
		t.Error("realRepositoryRoot(missing) is ok, want a refusal")
	}
}

func TestASiblingDirectoryWhoseNameStartsWithTheRepositoryNameIsOutside(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	sibling := repo + "-evil"
	if err := os.MkdirAll(sibling, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(sibling, filepath.Join(repo, "pkg", "sibling")); err != nil {
		t.Fatal(err)
	}

	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "pkg")); got != filepath.Join(repo, "pkg", "sibling") {
		t.Errorf("a link to %s = %q, want it named as leaving", sibling, got)
	}
}

func TestALinkToTheRepositoryRootItselfStaysInside(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	if err := os.Symlink(repo, filepath.Join(repo, "pkg", "self")); err != nil {
		t.Fatal(err)
	}

	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "pkg", "self")); got != "" {
		t.Errorf("linkLeavingRepository(link to the root) = %q, want none", got)
	}
}

func TestADirectoryReachedThroughALinkedParentThatLeavesIsNamed(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	if err := os.Symlink(outside, filepath.Join(repo, "linked")); err != nil {
		t.Fatal(err)
	}
	through := filepath.Join(repo, "linked", "pkg")

	if got := linkLeavingRepository(repoReal, through); got != through {
		t.Errorf("a directory under a linked parent = %q, want %q", got, through)
	}
}

func TestADirectoryThatCannotBeReadIsRefusedNotTrusted(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a directory cannot be made unreadable to root")
	}
	repoReal, repo, _ := containmentFixture(t)
	locked := filepath.Join(repo, "pkg", "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "pkg")); got == "" {
		t.Error("an unreadable directory under the compiler is trusted, want it refused")
	}
}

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
