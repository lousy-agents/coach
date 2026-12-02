package codesignalcli

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/pkg/codesignal"
)

func (s worktreePathSets) diagnostics() []codesignal.Diagnostic {
	sort.Strings(s.untracked)
	sort.Strings(s.staged)
	sort.Strings(s.modified)
	sort.Strings(s.unmerged)

	var diagnostics []codesignal.Diagnostic
	diagnostics = appendCategory(diagnostics, "untracked", s.untracked)
	diagnostics = appendCategory(diagnostics, "staged", s.staged)
	diagnostics = appendCategory(diagnostics, "modified", s.modified)
	diagnostics = appendCategory(diagnostics, "unmerged", s.unmerged)
	if len(diagnostics) > 0 {
		return diagnostics
	}
	return unsupportedOnlyDiagnostic(s.unsupported)
}

// readsAsConfiguration is whether an untracked file that is not a source could be something the scan was expected to read: a
// tsconfig or jsconfig, a package.json, or a project policy. Any other untracked file, a lockfile an install wrote for one,
// is not a change the committed report can be said to be missing.
func (s worktreePathSets) readsAsConfiguration(path string) bool {
	base := filepath.Base(path)
	if strings.HasPrefix(base, "tsconfig") || strings.HasPrefix(base, "jsconfig") || base == "package.json" {
		return true
	}
	for _, policy := range append([]string{defaultPolicyPath}, s.policyPaths...) {
		if gitrepo.SamePath(path, policy) {
			return true
		}
	}
	return false
}

type worktreePathSets struct {
	policyPaths                []string
	leaveOutUntrackedNonConfig bool
	untracked                  []string
	staged                     []string
	modified                   []string
	unmerged                   []string
	unsupported                []string
}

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

func (s *worktreePathSets) appendSupported(path string, untracked, staged, modified, unmerged bool) {
	if untracked {
		s.untracked = append(s.untracked, path)
	}
	if staged {
		s.staged = append(s.staged, path)
	}
	if modified {
		s.modified = append(s.modified, path)
	}
	if unmerged {
		s.unmerged = append(s.unmerged, path)
	}
}
