//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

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
