//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/projectreadiness"
)

func TestALinkOutOfTheRepositoryIsFoundAsALinkThatLeaves(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	mustSymlink(t, outside, filepath.Join(repo, "compiler", "out"))

	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "compiler")).cause; got != projectreadiness.RefusalCauseLeavesRepository {
		t.Fatalf("cause = %q, want %q", got, projectreadiness.RefusalCauseLeavesRepository)
	}
}

func TestATreePastTheEntryLimitIsFoundAsTooManyFilesAndNamedByItsDirectory(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	big := filepath.Join(repo, "big")
	fillWithFiles(t, big, maxContainmentEntries+1)

	got := linkLeavingRepository(repoReal, big)

	if got.cause != projectreadiness.RefusalCauseTooManyFiles || got.path != big {
		t.Fatalf("finding = %+v, want too many files, named by %q", got, big)
	}
}

func TestALinkLoopOnTheWayIsFoundAsUnreadableAndNotAsALinkThatLeaves(t *testing.T) {
	repoReal, repo, _ := containmentFixture(t)
	compiler := filepath.Join(repo, "compiler")
	mustSymlink(t, filepath.Join(compiler, "b"), filepath.Join(compiler, "a"))
	mustSymlink(t, filepath.Join(compiler, "a"), filepath.Join(compiler, "b"))

	if got := linkLeavingRepository(repoReal, compiler).cause; got != projectreadiness.RefusalCauseUnreadable {
		t.Fatalf("cause = %q, want %q", got, projectreadiness.RefusalCauseUnreadable)
	}
}

func TestAnUnreadableDirectoryIsFoundAsUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a directory with no permissions is readable by root, so this runs as a non-root user: `mise run acceptance-ci-env` runs it as non-root")
	}
	repoReal, repo, _ := containmentFixture(t)
	locked := filepath.Join(repo, "compiler", "locked")
	if err := os.MkdirAll(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	if got := linkLeavingRepository(repoReal, filepath.Join(repo, "compiler")).cause; got != projectreadiness.RefusalCauseUnreadable {
		t.Fatalf("cause = %q, want %q", got, projectreadiness.RefusalCauseUnreadable)
	}
}

func TestAnExportsRefusalIsFoundAsExportsOutsideThePackage(t *testing.T) {
	_, repo, _ := containmentFixture(t)
	compiler := filepath.Join(repo, "node_modules", "typescript")
	if err := os.MkdirAll(compiler, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(compiler, "package.json"), []byte(`{"exports":{"./unstable/sync":"../../pkg/a.js"}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if got := compilerLeavingRepository(repo, repo).cause; got != projectreadiness.RefusalCauseExportsOutsidePackage {
		t.Fatalf("cause = %q, want %q", got, projectreadiness.RefusalCauseExportsOutsidePackage)
	}
}

func TestARepositoryThatDoesNotResolveIsRefusedAsUnreadable(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone")

	if got := compilerLeavingRepository(missing, missing).cause; got != projectreadiness.RefusalCauseUnreadable {
		t.Fatalf("cause = %q, want %q", got, projectreadiness.RefusalCauseUnreadable)
	}
}
