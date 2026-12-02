package codesignalcli

import (
	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/projectcheck"
)

func collectWorktreePaths(entries []gitrepo.WorktreeEntry) worktreePathSets {
	var sets worktreePathSets
	for _, entry := range entries {
		sets.add(entry)
	}
	return sets
}

// collectCommittedScanWorktreePaths is collectWorktreePaths for a scan of the committed revision, which also leaves out the
// lockfiles Coach's own install remedy writes (projectcheck.IsUntrackedInstallLockfile).
func collectCommittedScanWorktreePaths(entries []gitrepo.WorktreeEntry) worktreePathSets {
	sets := worktreePathSets{leaveOutInstallLockfiles: true}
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
		if s.leaveOutInstallLockfiles && projectcheck.IsUntrackedInstallLockfile(entry) {
			return
		}
		s.unsupported = append(s.unsupported, entry.Path)
		return
	}
	s.appendSupported(entry.Path, untracked, staged, modified, unmerged)
}
