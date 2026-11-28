package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOwnedBase_ExistingRootIsJudgedAsToday(t *testing.T) {
	t.Run("a directory writable by its group only", func(t *testing.T) { expectRefusedWritable(t, 0o775) })
	t.Run("a directory writable by others only", func(t *testing.T) { expectRefusedWritable(t, 0o757) })

	t.Run("a symlink to a directory", func(t *testing.T) {
		base := filepath.Join(t.TempDir(), "cache")
		if err := os.Symlink(t.TempDir(), base); err != nil {
			t.Fatal(err)
		}

		expectRefusal(t, base, "the cache root "+base+" is not a directory")
	})

	t.Run("a regular file", func(t *testing.T) {
		base := filepath.Join(t.TempDir(), "cache")
		if err := os.WriteFile(base, []byte("file"), 0o600); err != nil {
			t.Fatal(err)
		}

		expectRefusal(t, base, "the cache root "+base+" is not a directory")
	})

	t.Run("a directory owned by another user", func(t *testing.T) {
		if os.Geteuid() != 0 {
			t.Skip("only root can hand a directory to another user, so this refusal cannot be provoked; run as root")
		}
		base := filepath.Join(t.TempDir(), "cache")
		if err := os.Mkdir(base, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chown(base, 12345, 12345); err != nil {
			t.Fatal(err)
		}

		expectRefusal(t, base, "the cache root "+base+" is owned by another user than uid 0")
	})
}

func TestOwnedBase_DanglingSymlinkIsRefusedAndNothingIsCreatedThroughIt(t *testing.T) {
	base := filepath.Join(t.TempDir(), "cache")
	target := filepath.Join(t.TempDir(), "missing")
	if err := os.Symlink(target, base); err != nil {
		t.Fatal(err)
	}

	expectRefusal(t, base, "the cache root "+base+" is not a directory")

	if _, statErr := os.Lstat(target); !os.IsNotExist(statErr) {
		t.Fatalf("expected the dangling target not to be created, lstat err = %v", statErr)
	}
}

func expectRefusedWritable(t *testing.T, mode os.FileMode) {
	t.Helper()
	base := filepath.Join(t.TempDir(), "cache")
	if err := os.Mkdir(base, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(base, mode); err != nil {
		t.Fatal(err)
	}

	expectRefusal(t, base, "the cache root "+base+" is writable by its group or by others")
}

func expectRefusal(t *testing.T, base, reason string) {
	t.Helper()
	got, err := baseAt(t, base)
	want := reason + "; remove it or set COACH_CI_ENV_CACHE"
	if got != "" || err == nil || err.Error() != want {
		t.Fatalf("ownedBase() = %q, %v, want no path and exactly %q", got, err, want)
	}
}
