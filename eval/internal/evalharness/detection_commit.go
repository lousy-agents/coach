package evalharness

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/lousy-agents/coach/eval/internal/evalgen"
)

// The identity and the date of every commit of a fixture, so that the same tree always commits to the same SHA and a
// manifest can declare it. The generator's operators shall commit with the same values.
const (
	detectionCommitName  = "coach-eval"
	detectionCommitEmail = "coach-eval@example.invalid"
	detectionCommitDate  = "2026-01-01T00:00:00+0000"
)

func detectionCommitEnv() []string {
	return []string{
		"GIT_AUTHOR_NAME=" + detectionCommitName, "GIT_AUTHOR_EMAIL=" + detectionCommitEmail,
		"GIT_COMMITTER_NAME=" + detectionCommitName, "GIT_COMMITTER_EMAIL=" + detectionCommitEmail,
		"GIT_AUTHOR_DATE=" + detectionCommitDate, "GIT_COMMITTER_DATE=" + detectionCommitDate,
	}
}

// detectionRepo is the temporary repository a fixture's two trees are committed to, base first.
type detectionRepo struct{ dir string }

// newDetectionRepo makes the repository in dir. A TypeScript fixture gets the pinned compiler under node_modules, the
// way an install would, kept out of the commits so that a SHA does not depend on it.
func newDetectionRepo(dir string, tools *evalgen.TypeScriptTools) (detectionRepo, error) {
	if output, err := runIn(dir, nil, "", "git", "init", "-q"); err != nil {
		return detectionRepo{}, fmt.Errorf("git init: %v: %s", err, output)
	}
	if tools != nil {
		if err := installCompilerPackages(tools.TSC, dir); err != nil {
			return detectionRepo{}, err
		}
		exclude := filepath.Join(dir, ".git", "info", "exclude")
		if err := os.WriteFile(exclude, []byte("node_modules/\n"), 0o644); err != nil {
			return detectionRepo{}, err
		}
	}
	return detectionRepo{dir: dir}, nil
}

// commit replaces the files of the repository with those of tree and commits them, returning the SHA.
func (r detectionRepo) commit(tree, message string) (string, error) {
	if err := r.clear(); err != nil {
		return "", err
	}
	if err := copyTree(tree, r.dir); err != nil {
		return "", err
	}
	for _, step := range [][]string{{"add", "-A"}, {"-c", "commit.gpgsign=false", "commit", "-q", "--no-verify", "--allow-empty", "-m", message}} {
		if output, err := runIn(r.dir, detectionCommitEnv(), "", "git", step...); err != nil {
			return "", fmt.Errorf("git %s: %v: %s", step[len(step)-1], err, output)
		}
	}
	sha, err := runIn(r.dir, nil, "", "git", "rev-parse", "HEAD")
	return strings.TrimSpace(sha), err
}

// checkout makes the working tree the one a commit holds.
func (r detectionRepo) checkout(sha string) error {
	if output, err := runIn(r.dir, nil, "", "git", "checkout", "-q", "--detach", sha); err != nil {
		return fmt.Errorf("git checkout %s: %v: %s", sha, err, output)
	}
	return nil
}

// clear removes everything the last tree left, except git's own files and the compiler.
func (r detectionRepo) clear() error {
	entries, err := os.ReadDir(r.dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.Name() == ".git" || entry.Name() == "node_modules" {
			continue
		}
		if err := os.RemoveAll(filepath.Join(r.dir, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

// copyTree copies the files of from into to, keeping their modes, which git records. A link is refused: it could point outside the tree.
func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, path)
		target := filepath.Join(to, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", path)
		}
		return copyFile(path, target)
	})
}

func copyFile(from, to string) error {
	content, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	info, err := os.Stat(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, content, info.Mode().Perm())
}
