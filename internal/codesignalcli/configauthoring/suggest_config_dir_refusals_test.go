package configauthoring

import (
	"os"
	"path/filepath"
	"testing"
)

func wantError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Fatalf("EnsureDefaultSuggestConfigDir error = %v, want exactly %q", err, want)
	}
}

func TestEnsureDefaultSuggestConfigDir_SymlinkIsRejectedAndNothingIsCreatedThroughIt(t *testing.T) {
	const want = `parent path component ".lousy-agents" is a symlink`

	t.Run("to a directory", func(t *testing.T) {
		root := t.TempDir()
		outside := t.TempDir()
		if err := os.Symlink(outside, filepath.Join(root, ".lousy-agents")); err != nil {
			t.Fatal(err)
		}

		wantError(t, EnsureDefaultSuggestConfigDir(root), want)

		if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
			t.Fatalf("expected nothing created through the symlink, got %v err=%v", entries, err)
		}
	})

	t.Run("dangling", func(t *testing.T) {
		root := t.TempDir()
		target := filepath.Join(t.TempDir(), "missing")
		if err := os.Symlink(target, filepath.Join(root, ".lousy-agents")); err != nil {
			t.Fatal(err)
		}

		wantError(t, EnsureDefaultSuggestConfigDir(root), want)

		if _, err := os.Lstat(target); !os.IsNotExist(err) {
			t.Fatalf("expected the dangling target not to be created, lstat err = %v", err)
		}
	})
}

func TestEnsureDefaultSuggestConfigDir_RegularFileIsRejected(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".lousy-agents"), []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}

	wantError(t, EnsureDefaultSuggestConfigDir(root), `parent path component ".lousy-agents" is not a directory`)
}
