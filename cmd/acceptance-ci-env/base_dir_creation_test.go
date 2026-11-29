package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// ownedBase creates a missing cache root and its parents at exactly 0755, judges what is on disk before it reports a
// creation failure, and returns the creation error only when nothing is there to judge.

// withoutUmask clears the process umask for the test, so a mode that grants more than 0755 cannot hide behind it.
func withoutUmask(t *testing.T) {
	t.Helper()
	previous := syscall.Umask(0)
	t.Cleanup(func() { syscall.Umask(previous) })
}

// reachableDir is a temporary directory that a non-root user can search, as judgeBase requires of a root-owned cache
// root. t.TempDir makes it and its parent 0700.
func reachableDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, path := range []string{filepath.Dir(dir), dir} {
		if err := os.Chmod(path, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func baseAt(t *testing.T, path string) (string, error) {
	t.Helper()
	t.Setenv("COACH_CI_ENV_CACHE", path)
	return ownedBase()
}

func TestOwnedBase_MissingRootIsCreatedWithItsParentsAtMode0755(t *testing.T) {
	withoutUmask(t)
	want := filepath.Join(reachableDir(t), "a", "b", "cache")

	got, err := baseAt(t, want)

	if err != nil || got != want {
		t.Fatalf("ownedBase() = %q, %v, want %q, nil", got, err, want)
	}
	info, statErr := os.Lstat(want)
	if statErr != nil || !info.IsDir() {
		t.Fatalf("expected a directory at %s, got info=%v err=%v", want, info, statErr)
	}
	if wantMode := os.FileMode(0o755); info.Mode().Perm() != wantMode {
		t.Fatalf("mode = %v, want %v", info.Mode().Perm(), wantMode)
	}
}

func TestOwnedBase_ExistingRootOwnedByThisUserAndClosedToOthersIsAccepted(t *testing.T) {
	base := filepath.Join(reachableDir(t), "cache")
	if err := os.Mkdir(base, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(base, 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := baseAt(t, base)

	if err != nil || got != base {
		t.Fatalf("ownedBase() = %q, %v, want %q, nil", got, err, base)
	}
}

func TestOwnedBase_FailureToCreateTheRootIsReturnedAsTheCreationError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions, so the creation cannot be made to fail; `mise run acceptance-ci-env` runs it as non-root")
	}
	parent := t.TempDir()
	if err := os.Chmod(parent, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o755) })

	got, err := baseAt(t, filepath.Join(parent, "cache"))

	if got != "" || err == nil || !strings.HasPrefix(err.Error(), "mkdir ") || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("ownedBase() = %q, %v, want no path and the mkdir permission error", got, err)
	}
}
