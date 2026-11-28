package configauthoring

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// These are pins for #932: EnsureDefaultSuggestConfigDir keeps its observable behaviour while it stops checking that
// the directory is missing before it creates it. Each holds on main and must keep holding.

// withoutUmask clears the process umask for the test, so a mode that grants more than 0755 cannot hide behind it.
func withoutUmask(t *testing.T) {
	t.Helper()
	previous := syscall.Umask(0)
	t.Cleanup(func() { syscall.Umask(previous) })
}

func TestEnsureDefaultSuggestConfigDir_MissingDirectoryIsCreatedWithMode0755(t *testing.T) {
	withoutUmask(t)
	root := t.TempDir()

	if err := EnsureDefaultSuggestConfigDir(root); err != nil {
		t.Fatalf("EnsureDefaultSuggestConfigDir() = %v, want nil", err)
	}

	info, err := os.Lstat(filepath.Join(root, ".lousy-agents"))
	if err != nil || !info.IsDir() {
		t.Fatalf("expected .lousy-agents to be a directory, got info=%v err=%v", info, err)
	}
	if want := os.FileMode(0o755); info.Mode().Perm() != want {
		t.Fatalf("mode = %v, want %v", info.Mode().Perm(), want)
	}
}

func TestEnsureDefaultSuggestConfigDir_ExistingDirectoryIsLeftUnchanged(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".lousy-agents")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "keep.txt"), []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := EnsureDefaultSuggestConfigDir(root); err != nil {
		t.Fatalf("EnsureDefaultSuggestConfigDir() = %v, want nil", err)
	}

	info, err := os.Lstat(dir)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("expected the directory untouched at mode 0700, got info=%v err=%v", info, err)
	}
	if kept, err := os.ReadFile(filepath.Join(dir, "keep.txt")); err != nil || string(kept) != "kept" {
		t.Fatalf("expected the file inside to remain, got %q err=%v", kept, err)
	}
}
