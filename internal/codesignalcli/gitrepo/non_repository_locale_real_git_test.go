package gitrepo

import (
	"strings"
	"testing"
)

// A directory in no repository is told apart from a question git could not answer by git's own refusal, which a git that
// speaks the reader's language words in that language; the directory is still left to the scan, which says it is not
// inside a Git worktree. (#1029, Key A's finding on the second place Coach reads git's words)
func TestADirectoryInNoRepositoryIsNamedWhateverLanguageGitSpeaks(t *testing.T) {
	aGitThatSpeaksTheLocale(t)
	dir := t.TempDir()

	if err := RefuseForeignGitDirectory(RunBytes, dir); err != nil {
		t.Fatalf("RefuseForeignGitDirectory: a directory in no repository is left to the scan, got %v", err)
	}
	_, err := ResolveBaselineRevision(dir)
	opErr, ok := operationalError(err)
	if !ok {
		t.Fatalf("ResolveBaselineRevision error = %v, want *OperationalError", err)
	}
	if !strings.Contains(opErr.Message, "is not inside a Git worktree") {
		t.Errorf("message = %q, want it to say the directory is not inside a Git worktree", opErr.Message)
	}
}
