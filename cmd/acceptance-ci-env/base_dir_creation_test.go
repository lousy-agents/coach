package main

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// root. t.TempDir makes it and its parent 0700.

func umaskNow() int {
	mask := syscall.Umask(0)
	syscall.Umask(mask)
	return mask
}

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
	want := filepath.Join(reachableDir(t), "a", "b", "cache")

	got, err := baseAt(t, want)

	if err != nil || got != want {
		t.Fatalf("ownedBase() = %q, %v, want %q, nil", got, err, want)
	}
	info, statErr := os.Lstat(want)
	if statErr != nil || !info.IsDir() {
		t.Fatalf("expected a directory at %s, got info=%v err=%v", want, info, statErr)
	}
	if wantMode := os.FileMode(0o755 &^ umaskNow()); info.Mode().Perm() != wantMode {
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
