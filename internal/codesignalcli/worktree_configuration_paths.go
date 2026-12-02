package codesignalcli

import (
	"path/filepath"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
)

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
