//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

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

func TestARepositoryThatDoesNotResolveIsRefused(t *testing.T) {
	if _, ok := realRepositoryRoot(filepath.Join(t.TempDir(), "gone")); ok {
		t.Error("realRepositoryRoot(missing) is ok, want a refusal")
	}
}
