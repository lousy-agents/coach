//go:build unix

package tstoolchain

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTheLinkNamedIsTheNearestOneToTheRootThatLeadsOut(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	inner := filepath.Join(repo, "pkg", "inner")
	if err := os.Symlink(outside, inner); err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(inner, "pkg")

	if got := firstLinkLeaving(repoReal, repo, entry); got != inner {
		t.Fatalf("firstLinkLeaving = %q, want %q", got, inner)
	}
	if got := namedLink(repoReal, repo, entry); got != inner {
		t.Fatalf("namedLink = %q, want %q", got, inner)
	}
}

func TestALinkInsideTheRepositoryIsNotTheOneNamed(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	store := filepath.Join(repo, "store")
	hop := filepath.Join(repo, "hop")
	if err := os.Symlink(store, hop); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(store, "out")); err != nil {
		t.Fatal(err)
	}

	spelled := filepath.Join(hop, "out")
	if got := firstLinkLeaving(repoReal, repo, spelled); got != spelled {
		t.Fatalf("firstLinkLeaving = %q, want the link that leads out as the path spells it, %q", got, spelled)
	}
}

func TestAnOffenderOutsideTheRepositoryIsNamedAsItIs(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	if got := namedLink(repoReal, repo, outside); got != outside {
		t.Fatalf("namedLink = %q, want %q", got, outside)
	}
}

func TestADirectoryWhoseTargetHoldsALinkOutIsRefused(t *testing.T) {
	repoReal, repo, outside := containmentFixture(t)
	target := filepath.Join(repo, "store", "target")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(target, "escape")); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(repo, "alias")
	if err := os.Symlink(target, alias); err != nil {
		t.Fatal(err)
	}

	if got := linkLeavingRepository(repoReal, alias); got != filepath.Join(target, "escape") {
		t.Fatalf("linkLeavingRepository = %q, want the link inside the resolved target", got)
	}
}

func TestTheNativePackageBesideWhatTheCompilerLinkResolvesToIsCheckedToo(t *testing.T) {
	_, repo, outside := containmentFixture(t)
	store := filepath.Join(repo, "store", "typescript")
	if err := os.MkdirAll(store, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(filepath.Dir(store), "@typescript"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, nativePackageDirNextTo(store)); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repo, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(store, filepath.Join(repo, "node_modules", "typescript")); err != nil {
		t.Fatal(err)
	}

	if got := compilerLeavingRepository(repo, repo); got == "" {
		t.Fatalf("compilerLeavingRepository = %q, want the native package that leads outside named", got)
	}
}

func TestARepositoryThatDoesNotResolveHasNoCompilerTrusted(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "gone")

	if got := compilerLeavingRepository(missing, missing); got == "" {
		t.Fatal("compilerLeavingRepository = \"\", want the unresolvable repository refused")
	}
}
