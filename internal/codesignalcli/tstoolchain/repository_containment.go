package tstoolchain

import (
	"os"
	"path/filepath"
	"strings"
)

// maxContainmentEntries bounds the walk of an installed compiler's directory. A real TypeScript package holds a few hundred
// entries, so a tree past it is not one, and a tree that big is refused and not walked on.
const maxContainmentEntries = 20000

// withinRealPath is whether path, with every link on it followed, is repoReal or below it. A path that does not exist is judged
// by its nearest ancestor that does: nothing is there to follow, but what it would be under may lead outside.
func withinRealPath(repoReal, path string) bool {
	for {
		resolved, err := filepath.EvalSymlinks(path)
		if err == nil {
			return resolved == repoReal || strings.HasPrefix(resolved, repoReal+string(filepath.Separator))
		}
		parent := filepath.Dir(path)
		if !os.IsNotExist(err) || parent == path {
			return false
		}
		path = parent
	}
}

// realRepositoryRoot is the repository root with its links followed, or false when it cannot be resolved, which is a refusal.
func realRepositoryRoot(repoRoot string) (string, bool) {
	real, err := filepath.EvalSymlinks(repoRoot)
	return real, err == nil
}

// rootLeavingRepository is the repository path of a selected root that, with every link followed, is not inside the repository,
// or "" when it is. A repository that does not resolve is refused as its own root.
func rootLeavingRepository(repoRoot, selected string) string {
	repoReal, resolvable := realRepositoryRoot(repoRoot)
	if !resolvable {
		return repositoryRelative(repoRoot, selected)
	}
	if !withinRealPath(repoReal, selected) {
		return repositoryRelative(repoRoot, firstLinkLeaving(repoReal, repoRoot, selected))
	}
	return ""
}

// compilerLeavingRepository is the repository path of the link, under the compiler installed for a project or on the way to it,
// that leads outside the repository, or "" when none does. Both packages are checked where they are used: the compiler
// directory with its links followed, and the native package beside the link and beside what the link resolves to, the second
// being where the analyzer looks when there is none beside the first.
func compilerLeavingRepository(repoRoot, manifestDir string) string {
	repoReal, resolvable := realRepositoryRoot(repoRoot)
	if !resolvable {
		return repositoryRelative(repoRoot, manifestDir)
	}
	compiler := filepath.Join(manifestDir, "node_modules", "typescript")
	dirs := []string{compiler, nativePackageDirNextTo(compiler)}
	if resolved, err := filepath.EvalSymlinks(compiler); err == nil {
		dirs = append(dirs, nativePackageDirNextTo(resolved))
	}
	for _, dir := range dirs {
		if leaving := linkLeavingRepository(repoReal, dir); leaving != "" {
			return repositoryPathOf(repoRoot, repoReal, namedLink(repoReal, repoRoot, leaving))
		}
	}
	if manifestLeavesPackage(compiler) {
		return repositoryPathOf(repoRoot, repoReal, filepath.Join(compiler, "package.json"))
	}
	return ""
}
