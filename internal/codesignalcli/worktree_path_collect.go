package codesignalcli

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
)

func collectWorktreePaths(entries []gitrepo.WorktreeEntry) worktreePathSets {
	var sets worktreePathSets
	for _, entry := range entries {
		sets.add(entry)
	}
	return sets
}

func (s *worktreePathSets) add(entry gitrepo.WorktreeEntry) {
	if entry.Path == "" {
		return
	}
	untracked, staged, modified, unmerged := gitrepo.ClassifyWorktreeStatus(entry.Code)
	if !untracked && !staged && !modified && !unmerged {
		return
	}
	if !supportedWorktreePath(entry.Path) {
		s.unsupported = append(s.unsupported, entry.Path)
		return
	}
	s.appendSupported(entry.Path, untracked, staged, modified, unmerged)
}
