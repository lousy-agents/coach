package tstoolchain

import (
	"os"
	"path/filepath"
	"strings"
)

// firstLinkLeaving is the link on the way from the repository root to path, the nearest to the root, that leads outside the
// repository, or path itself when no single link on the way does. It names the link a user has to change.
func firstLinkLeaving(repoReal, repoRoot, path string) string {
	relative, err := filepath.Rel(repoRoot, path)
	if err != nil {
		return path
	}
	current := repoRoot
	for _, element := range strings.Split(relative, string(filepath.Separator)) {
		current = filepath.Join(current, element)
		info, err := os.Lstat(current)
		if err != nil {
			return path
		}
		if info.Mode()&os.ModeSymlink != 0 && !withinRealPath(repoReal, current) {
			return current
		}
	}
	return path
}

// repositoryRelative is path as the repository names it, for a message.
func repositoryRelative(repoRoot, path string) string {
	relative, err := filepath.Rel(repoRoot, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(relative)
}

// repositoryPathOf is path as the repository names it, whether it is spelled from the repository root or from its real path.
func repositoryPathOf(repoRoot, repoReal, path string) string {
	if strings.HasPrefix(path, repoReal+string(filepath.Separator)) && !strings.HasPrefix(path, repoRoot+string(filepath.Separator)) {
		return repositoryRelative(repoReal, path)
	}
	return repositoryRelative(repoRoot, path)
}

// namedPart is the path to name for a finding: for a link that leaves, the nearest link to the root on the way to it that leads
// out, when the path is spelled from the repository root, and the path itself otherwise, which is a real path inside the
// repository.
func namedPart(repoReal, repoRoot string, finding containmentFinding) string {
	if finding.cause == leavesRepository.cause && strings.HasPrefix(finding.path, repoRoot+string(filepath.Separator)) {
		return firstLinkLeaving(repoReal, repoRoot, finding.path)
	}
	return finding.path
}
