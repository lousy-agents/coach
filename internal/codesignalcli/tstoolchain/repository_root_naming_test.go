//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestARootThatLeavesTheRepositoryIsNamedByTheLinkThatLeads(t *testing.T) {
	_, repo, outside := containmentFixture(t)
	if err := os.Symlink(outside, filepath.Join(repo, "app")); err != nil {
		t.Fatal(err)
	}

	if got := rootLeavingRepository(repo, filepath.Join(repo, "app", "sub")); got != "app" {
		t.Fatalf("rootLeavingRepository = %q, want the link, %q", got, "app")
	}
}

func TestARootInsideTheRepositoryIsNotRefused(t *testing.T) {
	_, repo, _ := containmentFixture(t)

	if got := rootLeavingRepository(repo, filepath.Join(repo, "pkg", "new")); got != "" {
		t.Fatalf("rootLeavingRepository = %q, want none", got)
	}
}
