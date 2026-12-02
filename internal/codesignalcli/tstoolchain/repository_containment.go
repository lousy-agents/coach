package tstoolchain

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// maxContainmentEntries bounds the walk of an installed compiler's directory. A real TypeScript package holds a few hundred
// entries, so a tree past it is not one, and a tree that big is refused and not walked on.
const maxContainmentEntries = 20000

// withinRealPath is whether path, with every link on it followed, is repoReal or below it. A path that does not exist is
// within: there is nothing there to follow.
func withinRealPath(repoReal, path string) bool {
	resolved, err := filepath.EvalSymlinks(path)
	if os.IsNotExist(err) {
		return true
	}
	if err != nil {
		return false
	}
	return resolved == repoReal || strings.HasPrefix(resolved, repoReal+string(filepath.Separator))
}

// realRepositoryRoot is the repository root with its links followed, or false when it cannot be resolved, which is a refusal.
func realRepositoryRoot(repoRoot string) (string, bool) {
	real, err := filepath.EvalSymlinks(repoRoot)
	return real, err == nil
}

// linkLeavingRepository is the first path at or under dir that is, or contains, a link that leads outside the repository, or
// "" when none does. The walk does not follow a link: it asks where each one leads. A link that points nowhere reads
// nothing, so it is not one that leaves.
func linkLeavingRepository(repoReal, dir string) string {
	if !withinRealPath(repoReal, dir) {
		return dir
	}
	offender := ""
	seen := 0
	_ = filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		seen++
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil || seen > maxContainmentEntries {
			offender = path
			return fs.SkipAll
		}
		if entry.Type()&fs.ModeSymlink != 0 && !withinRealPath(repoReal, path) {
			offender = path
			return fs.SkipAll
		}
		return nil
	})
	return offender
}

// repositoryRelative is path as the repository names it, for a message.
func repositoryRelative(repoRoot, path string) string {
	relative, err := filepath.Rel(repoRoot, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(relative)
}

// rootLeavingRepository is the repository path of a selected root that, with every link followed, is not inside the repository,
// or "" when it is. A repository that does not resolve is refused as its own root.
func rootLeavingRepository(repoRoot, selected string) string {
	repoReal, resolvable := realRepositoryRoot(repoRoot)
	if !resolvable || !withinRealPath(repoReal, selected) {
		return repositoryRelative(repoRoot, selected)
	}
	return ""
}

// compilerLeavingRepository is the repository path of the first link under the compiler installed for a project, in its package
// and in the native package beside it, that leads outside the repository, or "" when none does.
func compilerLeavingRepository(repoRoot, manifestDir string) string {
	repoReal, resolvable := realRepositoryRoot(repoRoot)
	if !resolvable {
		return repositoryRelative(repoRoot, manifestDir)
	}
	compiler := filepath.Join(manifestDir, "node_modules", "typescript")
	for _, dir := range []string{compiler, nativePackageDirNextTo(compiler)} {
		if leaving := linkLeavingRepository(repoReal, dir); leaving != "" {
			return repositoryRelative(repoRoot, leaving)
		}
	}
	return ""
}
