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

// locate finds every repository that holds dir, as git does but without
// running it: each directory up the tree with a .git entry, and the one that
// GIT_DIR and GIT_WORK_TREE name. Each brings its other work trees.
func locate(dir string) repository {
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	var found repository
	if gitDir := os.Getenv("GIT_DIR"); gitDir != "" {
		gitDir = absoluteFrom(dir, gitDir)
		workTree := dir
		if named := os.Getenv("GIT_WORK_TREE"); named != "" {
			workTree = absoluteFrom(dir, named)
		}
		found.add(workTree)
		found.addWorktrees(gitDir)
	}
	for {
		dotGit := filepath.Join(dir, ".git")
		if info, err := os.Stat(dotGit); err == nil {
			// A home directory that is itself a repository, as one of
			// dotfiles is, does not make everything under it part of a
			// repository nested there.
			if len(found.roots) > 0 && isHome(dir) {
				return found
			}
			found.add(dir)
			if info.IsDir() {
				found.addWorktrees(dotGit)
			} else if line, ok := firstLine(dotGit); ok {
				found.addWorktrees(absoluteFrom(dir, strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))))
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return found
		}
		dir = parent
	}
}

func isHome(dir string) bool {
	home, err := os.UserHomeDir()
	return err == nil && sameDirectory(home, dir)
}

func absoluteFrom(base, name string) string {
	name = filepath.FromSlash(name)
	if filepath.IsAbs(name) {
		return filepath.Clean(name)
	}
	return filepath.Join(base, name)
}

func (r *repository) add(root string) {
	if !slices.Contains(r.roots, root) {
		r.roots = append(r.roots, root)
	}
}

// addWorktrees adds the work trees of the repository that gitDir belongs to:
// the one beside a common directory named .git, and each linked one.
func (r *repository) addWorktrees(gitDir string) {
	common := gitDir
	if line, ok := firstLine(filepath.Join(gitDir, "commondir")); ok {
		common = absoluteFrom(gitDir, line)
	}
	if filepath.Base(common) == ".git" {
		r.add(filepath.Dir(common))
	}
	records, err := filepath.Glob(filepath.Join(common, "worktrees", "*", "gitdir"))
	if err != nil {
		return
	}
	for _, record := range records {
		if line, ok := firstLine(record); ok {
			r.add(filepath.Dir(absoluteFrom(filepath.Dir(record), line)))
		}
	}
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

// personalDirectories are where a person keeps their own programs under a
// home directory.
var personalDirectories = []string{".local/bin", "bin", "go/bin", ".cargo/bin", ".local/share/mise", ".asdf", ".nvm", ".volta"}

// holds reports whether name is, or lies under, a directory the repository
// supplies. Directories are compared as files, so neither a link nor a
// different letter case on a filesystem that ignores case hides one.
func (r repository) holds(name string) bool {
	spellings := []string{filepath.Clean(name)}
	if resolved, err := filepath.EvalSymlinks(name); err == nil {
		spellings = append(spellings, resolved)
	}
	for _, root := range r.roots {
		for _, spelled := range spellings {
			if under(spelled, root) && !personalInDotfiles(spelled, root) {
				return true
			}
		}
	}
	return false
}

// personalInDotfiles reports whether name is one of the person's own program
// directories in a repository whose root is their home directory, as one of
// dotfiles is.
func personalInDotfiles(name, root string) bool {
	home, err := os.UserHomeDir()
	if err != nil || inNodeModules(name) || !sameDirectory(home, root) {
		return false
	}
	return slices.ContainsFunc(personalDirectories, func(personal string) bool {
		return under(name, filepath.Join(root, filepath.FromSlash(personal)))
	})
}

func sameDirectory(a, b string) bool {
	first, firstErr := os.Stat(a)
	second, secondErr := os.Stat(b)
	return firstErr == nil && secondErr == nil && os.SameFile(first, second)
}

// Supplies reports whether name lies in the repository that holds
// workingDir or in one of its work trees, with no exception.
func Supplies(workingDir, name string) bool {
	r := locate(workingDir)
	spellings := []string{filepath.Clean(name)}
	if resolved, err := filepath.EvalSymlinks(name); err == nil {
		spellings = append(spellings, resolved)
	}
	return slices.ContainsFunc(r.roots, func(root string) bool {
		return slices.ContainsFunc(spellings, func(spelled string) bool { return under(spelled, root) })
	})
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
