package hostpath

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// repository is the directories whose files the scanned repository supplies.
type repository struct {
	roots []string
}

// locate finds the repository holding dir by its .git entry, as git does, but
// without running git. A directory in no repository supplies nothing.
func locate(dir string) repository {
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	for {
		dotGit := filepath.Join(dir, ".git")
		if info, err := os.Stat(dotGit); err == nil {
			if info.IsDir() {
				return repository{roots: append([]string{dir}, linkedWorktrees(dotGit)...)}
			}
			return repository{roots: append([]string{dir}, relatedRoots(dotGit)...)}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return repository{}
		}
		dir = parent
	}
}

// linkedWorktrees are the work trees that a git directory records.
func linkedWorktrees(gitDir string) []string {
	records, err := filepath.Glob(filepath.Join(gitDir, "worktrees", "*", "gitdir"))
	if err != nil {
		return nil
	}
	var roots []string
	for _, record := range records {
		if line, ok := firstLine(record); ok {
			roots = append(roots, filepath.Dir(line))
		}
	}
	return roots
}

// relatedRoots are the other work trees of a linked worktree, or the
// superproject of a submodule, both of which a .git file points to.
func relatedRoots(dotGit string) []string {
	line, ok := firstLine(dotGit)
	if !ok {
		return nil
	}
	gitDir := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(filepath.Dir(dotGit), gitDir)
	}
	separator := string(filepath.Separator)
	marker := separator + ".git" + separator
	at := strings.Index(gitDir, marker)
	if at < 0 {
		return nil
	}
	common := gitDir[:at+len(marker)-1]
	return append([]string{gitDir[:at]}, linkedWorktrees(common)...)
}

func firstLine(name string) (string, bool) {
	info, err := os.Stat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 4<<10 {
		return "", false
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return "", false
	}
	line, _, _ := strings.Cut(string(data), "\n")
	return strings.TrimSpace(line), true
}

// holds reports whether name is, or lies under, a directory the repository
// supplies. Directories are compared as files, so neither a link nor a
// different letter case on a filesystem that ignores case hides one.
//
// A root that also holds the home directory, as a repository of dotfiles does,
// would take the person's own programs with it, so only what it holds under
// node_modules counts.
func (r repository) holds(name string) bool {
	spellings := []string{filepath.Clean(name)}
	if resolved, err := filepath.EvalSymlinks(name); err == nil {
		spellings = append(spellings, resolved)
	}
	home, homeErr := os.UserHomeDir()
	for _, root := range r.roots {
		holdsHome := homeErr == nil && under(home, root)
		for _, spelled := range spellings {
			if under(spelled, root) && (!holdsHome || inNodeModules(spelled)) {
				return true
			}
		}
	}
	return false
}

func under(name, root string) bool {
	rootInfo, err := os.Stat(root)
	if err != nil {
		return false
	}
	for {
		if info, err := os.Stat(name); err == nil && os.SameFile(info, rootInfo) {
			return true
		}
		parent := filepath.Dir(name)
		if parent == name {
			return false
		}
		name = parent
	}
}

func inNodeModules(name string) bool {
	return slices.Contains(strings.Split(name, string(filepath.Separator)), "node_modules")
}
