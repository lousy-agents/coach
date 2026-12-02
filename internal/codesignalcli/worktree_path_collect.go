package codesignalcli

import "github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"

func collectWorktreePaths(entries []gitrepo.WorktreeEntry) worktreePathSets {
	var sets worktreePathSets
	for _, entry := range entries {
		sets.add(entry)
	}
	return sets
}

// collectCommittedScanWorktreePaths is collectWorktreePaths for a scan of the committed revision, which also leaves out an
// untracked file that is neither a source nor a configuration the scan reads (readsAsConfiguration).
func collectCommittedScanWorktreePaths(entries []gitrepo.WorktreeEntry, policyPaths []string) worktreePathSets {
	sets := worktreePathSets{policyPaths: policyPaths, leaveOutUntrackedNonConfig: true}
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
		if s.leaveOutUntrackedNonConfig && untracked && !staged && !modified && !unmerged && !s.readsAsConfiguration(entry.Path) {
			return
		}
		s.unsupported = append(s.unsupported, entry.Path)
		return
	}
	s.appendSupported(entry.Path, untracked, staged, modified, unmerged)
}
