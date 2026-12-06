//go:build unix

package tstoolchain

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func mustSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

func TestADirectoryLinkInsideTheRepositoryHasItsTargetWalked(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	root := filepath.Join(repo, "compiler")
	target := filepath.Join(repo, "store", "dist")
	mustSymlink(t, outside, filepath.Join(target, "out"))
	mustSymlink(t, target, filepath.Join(root, "dist"))

	got := linkLeavingRepository(repoReal, root)

	if got != filepath.Join(target, "out") {
		t.Fatalf("linkLeavingRepository = %q, want the link out under the target, %q", got, filepath.Join(target, "out"))
	}
}

func TestEachHopOfAChainOfDirectoryLinksInsideTheRepositoryIsWalked(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	root := filepath.Join(repo, "compiler")
	first, second := filepath.Join(repo, "store", "a"), filepath.Join(repo, "store", "b")
	mustSymlink(t, second, filepath.Join(first, "next"))
	mustSymlink(t, outside, filepath.Join(second, "out"))
	mustSymlink(t, first, filepath.Join(root, "dist"))

	if got := linkLeavingRepository(repoReal, root); got != filepath.Join(second, "out") {
		t.Fatalf("linkLeavingRepository = %q, want the link out at the end of the chain, %q", got, filepath.Join(second, "out"))
	}
}

func TestDirectoryLinksInsideTheRepositoryThatLoopAreWalkedOnceAndAccepted(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	root := filepath.Join(repo, "compiler")
	first, second := filepath.Join(repo, "store", "a"), filepath.Join(repo, "store", "b")
	mustSymlink(t, second, filepath.Join(first, "next"))
	mustSymlink(t, first, filepath.Join(second, "back"))
	mustSymlink(t, first, filepath.Join(root, "dist"))

	if got := linkLeavingRepository(repoReal, root); got != "" {
		t.Fatalf("linkLeavingRepository = %q, want a loop inside the repository accepted", got)
	}
}

func TestALinkToAFileInsideTheRepositoryIsAccepted(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	root := filepath.Join(repo, "compiler")
	mustSymlink(t, filepath.Join(repo, "pkg", "a.js"), filepath.Join(root, "entry.js"))

	if got := linkLeavingRepository(repoReal, root); got != "" {
		t.Fatalf("linkLeavingRepository = %q, want a link to a file inside the repository accepted", got)
	}
}

func fillWithFiles(t *testing.T, dir string, count int) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < count; i++ {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%05d", i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTheEntryLimitCountsEveryDirectoryTheWalkEnters(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	root := filepath.Join(repo, "compiler")
	for _, name := range []string{"one", "two"} {
		dir := filepath.Join(repo, "store", name)
		fillWithFiles(t, dir, maxContainmentEntries*6/10)
		mustSymlink(t, dir, filepath.Join(root, name))
	}

	if got := linkLeavingRepository(repoReal, root); got == "" {
		t.Fatal("linkLeavingRepository = \"\", want the two directories together past the limit refused")
	}
}
