//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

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
		t.Skip("a directory cannot be made unreadable to root; `mise run acceptance-ci-env` runs it as non-root")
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

func TestARelativeLinkWithDotDotThatLeavesTheRepositoryIsNamed(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	if err := os.Symlink(filepath.Join("..", "..", "outside", "pkg"), filepath.Join(repo, "pkg", "up")); err != nil {
		t.Fatal(err)
	}

	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "pkg")); got != filepath.Join(repo, "pkg", "up") {
		t.Errorf("a .. link out = %q, want pkg/up", got)
	}
}
