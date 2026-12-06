//go:build unix

package tstoolchain

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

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
