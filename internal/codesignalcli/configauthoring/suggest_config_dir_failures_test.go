package configauthoring

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func requireNonRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions, so this refusal cannot be provoked; `mise run acceptance-ci-env` runs it as non-root")
	}
}

func TestEnsureDefaultSuggestConfigDir_FailureToCreateNamesTheDestinationPath(t *testing.T) {
	requireNonRoot(t)
	root := t.TempDir()
	if err := os.Chmod(root, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o755) })

	err := EnsureDefaultSuggestConfigDir(root)

	if err == nil || !strings.HasPrefix(err.Error(), ".lousy-agents/coach.json: ") || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("EnsureDefaultSuggestConfigDir error = %v, want one naming .lousy-agents/coach.json with permission denied", err)
	}
	if _, statErr := os.Lstat(filepath.Join(root, ".lousy-agents")); !os.IsNotExist(statErr) {
		t.Fatalf("expected nothing created, lstat err = %v", statErr)
	}
}

func TestEnsureDefaultSuggestConfigDir_FailureToInspectNamesTheDirectory(t *testing.T) {
	requireNonRoot(t)
	root := t.TempDir()
	if err := os.Chmod(root, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o755) })

	err := EnsureDefaultSuggestConfigDir(root)

	if err == nil || !strings.HasPrefix(err.Error(), ".lousy-agents: ") || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("EnsureDefaultSuggestConfigDir error = %v, want one naming .lousy-agents with permission denied", err)
	}
}
