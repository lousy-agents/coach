package pkgmanager

import (
	"path/filepath"
	"sort"
	"strings"
)

// lockfilesFoundClause names the lockfiles on disk in the package contexts, relative to the worktree root, so an ambiguity says
// which files disagree, an untracked one included. It is empty when no lockfile is on disk, as when a packageManager pin and
// a lockfile disagree.
func lockfilesFoundClause(worktreeRoot string, contexts []string) string {
	var found []string
	for _, packageDir := range contexts {
		found = append(found, lockfilesIn(worktreeRoot, packageDir)...)
	}
	if len(found) == 0 {
		return ""
	}
	sort.Strings(found)
	return "lockfiles found: " + strings.Join(found, ", ")
}

func lockfilesIn(worktreeRoot, packageDir string) []string {
	var found []string
	for basename := range LockfileBasenames {
		if fileExists(filepath.Join(packageDir, basename)) {
			found = append(found, relativeTo(worktreeRoot, filepath.Join(packageDir, basename)))
		}
	}
	return found
}

func relativeTo(root, name string) string {
	relative, err := filepath.Rel(root, name)
	if err != nil {
		return filepath.ToSlash(name)
	}
	return filepath.ToSlash(relative)
}
