//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAMissingPathUnderADirectoryInTheRepositoryIsWithin(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)

	if !withinRealPath(repoReal, filepath.Join(repo, "pkg", "missing", "deeper")) {
		t.Fatal("a missing path under a directory in the repository is outside, want within")
	}
}

func TestAMissingPathUnderALinkThatLeadsOutIsNotWithin(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	if err := os.Symlink(outside, filepath.Join(repo, "app")); err != nil {
		t.Fatal(err)
	}

	if withinRealPath(repoReal, filepath.Join(repo, "app", "missing", "deeper")) {
		t.Fatal("a missing path under a link that leads out is within, want outside")
	}
}

func TestALinkLoopIsNotWithinTheRepository(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	first, second := filepath.Join(repo, "loop-a"), filepath.Join(repo, "loop-b")
	if err := os.Symlink(second, first); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(first, second); err != nil {
		t.Fatal(err)
	}

	if withinRealPath(repoReal, first) {
		t.Fatal("a link loop is within the repository, want it refused")
	}
}
