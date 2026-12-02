package projectcheck

import (
	"testing"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
)

func TestAnUntrackedLockfileTheInstallRemedyWritesIsNotARelevantChange(t *testing.T) {
	tests := []struct {
		name  string
		entry gitrepo.WorktreeEntry
		want  bool
	}{
		{name: "untracked package-lock.json", entry: gitrepo.WorktreeEntry{Code: "??", Path: "package-lock.json"}, want: false},
		{name: "untracked pnpm-lock.yaml", entry: gitrepo.WorktreeEntry{Code: "??", Path: "pnpm-lock.yaml"}, want: false},
		{name: "untracked yarn.lock", entry: gitrepo.WorktreeEntry{Code: "??", Path: "yarn.lock"}, want: false},
		{name: "untracked bun.lock", entry: gitrepo.WorktreeEntry{Code: "??", Path: "bun.lock"}, want: false},
		{name: "untracked bun.lockb", entry: gitrepo.WorktreeEntry{Code: "??", Path: "bun.lockb"}, want: false},
		{name: "untracked lockfile in a nested package", entry: gitrepo.WorktreeEntry{Code: "??", Path: "tools/package-lock.json"}, want: false},
		{name: "modified tracked lockfile", entry: gitrepo.WorktreeEntry{Code: " M", Path: "package-lock.json"}, want: true},
		{name: "staged new lockfile", entry: gitrepo.WorktreeEntry{Code: "A ", Path: "package-lock.json"}, want: true},
		{name: "untracked package.json", entry: gitrepo.WorktreeEntry{Code: "??", Path: "package.json"}, want: true},
		{name: "untracked .npmrc, which an install does not write", entry: gitrepo.WorktreeEntry{Code: "??", Path: ".npmrc"}, want: true},
		{name: "untracked npm-shrinkwrap.json, which an install does not write", entry: gitrepo.WorktreeEntry{Code: "??", Path: "npm-shrinkwrap.json"}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsRelevantDirtyEntry(tt.entry, []string{"."}, ".lousy-agents/coach.json"); got != tt.want {
				t.Fatalf("IsRelevantDirtyEntry(%+v) = %v, want %v", tt.entry, got, tt.want)
			}
		})
	}
}
