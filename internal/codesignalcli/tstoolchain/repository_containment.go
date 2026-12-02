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
// "" when none does. A directory that is itself a link is resolved first and its target walked, because a walk does not enter
// a root that is a link; the walk then asks where each link under it leads and does not follow one. A link that points nowhere
// reads nothing, so it is not one that leaves.
func linkLeavingRepository(repoReal, dir string) string {
	resolved, err := filepath.EvalSymlinks(dir)
	if os.IsNotExist(err) {
		return ""
	}
	if err != nil || !withinRealPath(repoReal, resolved) {
		return dir
	}
	offender := ""
	seen := 0
	_ = filepath.WalkDir(resolved, func(path string, entry fs.DirEntry, err error) error {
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

// rootLeavingRepository is the repository path of a selected root that, with every link followed, is not inside the repository,
// or "" when it is. A repository that does not resolve is refused as its own root.
func rootLeavingRepository(repoRoot, selected string) string {
	repoReal, resolvable := realRepositoryRoot(repoRoot)
	if !resolvable || !withinRealPath(repoReal, selected) {
		return repositoryRelative(repoRoot, selected)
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
	return ""
}

// namedLink is the link to name for an offending path: the nearest link to the root on the way to it that leads out, when the
// path is spelled from the repository root, and the path otherwise, which is a real path inside the repository.
func namedLink(repoReal, repoRoot, offender string) string {
	if strings.HasPrefix(offender, repoRoot+string(filepath.Separator)) {
		return firstLinkLeaving(repoReal, repoRoot, offender)
	}
	return offender
}
