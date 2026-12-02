//go:build unix

package tstoolchain

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestAMissingPathIsJudgedByTheNearestAncestorThatExists(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	if err := os.Symlink(outside, filepath.Join(repo, "app")); err != nil {
		t.Fatal(err)
	}

	tests := map[string]struct {
		path string
		want bool
	}{
		"missing under a directory in the repository": {filepath.Join(repo, "pkg", "missing", "deeper"), true},
		"missing under a link that leads out":         {filepath.Join(repo, "app", "missing", "deeper"), false},
		"missing at the repository root":              {filepath.Join(repo, "missing"), true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			if got := withinRealPath(repoReal, tc.path); got != tc.want {
				t.Fatalf("withinRealPath(%q) = %v, want %v", tc.path, got, tc.want)
			}
		})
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

func TestADirectoryPastTheEntryLimitIsRefusedNotWalkedOn(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	big := filepath.Join(repo, "big")
	if err := os.MkdirAll(big, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i <= maxContainmentEntries; i++ {
		if err := os.WriteFile(filepath.Join(big, fmt.Sprintf("f%05d", i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if got := linkLeavingRepository(repoReal, big); got == "" {
		t.Fatal("linkLeavingRepository = \"\", want a tree past the entry limit refused")
	}
}

func TestOfTwoLinksOutOnAPathTheNearestToTheRootIsNamed(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	elsewhere := filepath.Join(filepath.Dir(outside), "elsewhere")
	if err := os.MkdirAll(elsewhere, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(outside, "second")); err != nil {
		t.Fatal(err)
	}
	first := filepath.Join(repo, "first")
	if err := os.Symlink(outside, first); err != nil {
		t.Fatal(err)
	}

	got := firstLinkLeaving(repoReal, repo, filepath.Join(first, "second", "file"))

	if got != first {
		t.Fatalf("firstLinkLeaving = %q, want the nearest, %q", got, first)
	}
}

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
