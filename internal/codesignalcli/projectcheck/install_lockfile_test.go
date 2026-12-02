package projectcheck

import (
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
)

func TestAnUntrackedLockfileTheInstallRemedyWritesIsNotARelevantChange(t *testing.T) {
	expectRelevant(t, "untracked package-lock.json", "??", "package-lock.json", false)
	expectRelevant(t, "untracked pnpm-lock.yaml", "??", "pnpm-lock.yaml", false)
	expectRelevant(t, "untracked yarn.lock", "??", "yarn.lock", false)
	expectRelevant(t, "untracked bun.lock", "??", "bun.lock", false)
	expectRelevant(t, "untracked bun.lockb", "??", "bun.lockb", false)
	expectRelevant(t, "untracked lockfile in a nested package", "??", "tools/package-lock.json", false)
	expectRelevant(t, "modified tracked lockfile", " M", "package-lock.json", true)
	expectRelevant(t, "staged new lockfile", "A ", "package-lock.json", true)
	expectRelevant(t, "untracked package.json", "??", "package.json", true)
	expectRelevant(t, "untracked .npmrc, which an install does not write", "??", ".npmrc", true)
	expectRelevant(t, "untracked npm-shrinkwrap.json, which an install does not write", "??", "npm-shrinkwrap.json", true)
}

func expectRelevant(t *testing.T, name, code, path string, want bool) {
	t.Helper()
	entry := gitrepo.WorktreeEntry{Code: code, Path: path}
	if got := IsRelevantDirtyEntry(entry, []string{"."}, ".lousy-agents/coach.json"); got != want {
		t.Fatalf("%s: IsRelevantDirtyEntry(%+v) = %v, want %v", name, entry, got, want)
	}
}
