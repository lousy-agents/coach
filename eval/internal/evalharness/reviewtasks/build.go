package reviewtasks

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// Variant says which of a task's patches a tree carries. A problem that is not listed gets its clean version.
type Variant struct {
	Problems []string
	Solution bool
}

// Build writes the task to dir as a Git repository: tree/ is HEAD, and wip.patch, the problems or their clean versions,
// and the solution when asked for are uncommitted changes. The same task and variant give the same HEAD everywhere,
// whatever the user's own Git configuration says.
func (t Task) Build(ctx context.Context, dir string, variant Variant) error {
	repository, err := t.commitTree(ctx, dir)
	if err != nil {
		return err
	}
	patches, err := t.patches(variant)
	if err != nil {
		return err
	}
	for _, patch := range patches {
		if err := repository.run("apply", "--whitespace=nowarn", patch); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(patch), err)
		}
	}
	return nil
}

func (t Task) commitTree(ctx context.Context, dir string) (gitIn, error) {
	err := copyTree(filepath.Join(t.Dir, "tree"), dir)
	if err == nil && t.NoRules {
		err = dropRules(dir)
	}
	repository := gitIn{ctx: ctx, dir: dir}
	if err != nil {
		return repository, err
	}
	return repository, repository.commitAll()
}

// ErrDiffDoesNotApply is returned by BuildFrom for a diff that was not made from this task.
var ErrDiffDoesNotApply = errors.New("the diff does not apply to the task")

// BuildFrom writes the task's HEAD to dir and applies a diff of uncommitted changes to it, such as one that a raw
// record holds.
func (t Task) BuildFrom(ctx context.Context, dir, diff string) error {
	repository, err := t.commitTree(ctx, dir)
	if err != nil {
		return err
	}
	if strings.TrimSpace(diff) == "" {
		return nil
	}
	if err := repository.runWith(strings.NewReader(diff), "apply", "--whitespace=nowarn", "-"); err != nil {
		return errors.Join(ErrDiffDoesNotApply, err)
	}
	return nil
}

// TreeHash is the SHA-256 of Git's listing of a repository's files as they are now, untracked ones included. A raw
// record names the task's tree by it.
func TreeHash(ctx context.Context, dir string) (string, error) {
	index, err := os.MkdirTemp("", "review-index-")
	if err != nil {
		return "", err
	}
	defer func() { _ = os.RemoveAll(index) }()
	repository := gitIn{ctx: ctx, dir: dir, index: filepath.Join(index, "index")}
	if err := errors.Join(repository.run("read-tree", "HEAD"), repository.run("add", "--all")); err != nil {
		return "", err
	}
	listing, err := repository.command("-c", "core.quotePath=false", "ls-files", "--stage").Output()
	if err != nil {
		return "", fmt.Errorf("git ls-files: %w", err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(listing)), nil
}

// Diff is the difference between two directories in dir, with paths relative to them.
func Diff(ctx context.Context, dir, from, to string) (string, error) {
	output, err := gitIn{ctx: ctx, dir: dir}.command("-c", "core.quotePath=false", "diff", "--no-index", "--no-prefix", "--no-color", "--no-ext-diff", from, to).Output()
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return "", fmt.Errorf("git diff: %w", err)
	}
	difference := []string{}
	for line := range strings.Lines(string(output)) {
		if strings.HasPrefix(line, "diff --git ") || strings.HasPrefix(line, "index ") {
			continue
		}
		for marker, root := range map[string]string{"--- ": from, "+++ ": to} {
			if path, header := strings.CutPrefix(line, marker+root+"/"); header {
				line = marker + path
			}
		}
		difference = append(difference, line)
	}
	return strings.Join(difference, ""), nil
}

func (t Task) patches(variant Variant) ([]string, error) {
	key, err := t.Key()
	if err != nil {
		return nil, err
	}
	patches := []string{filepath.Join(t.Dir, "wip.patch")}
	unused := slices.Clone(variant.Problems)
	for _, problem := range key.Problems {
		name := filepath.Join("clean", filepath.Base(problem.CleanPatch))
		if i := slices.Index(unused, problem.ID); i >= 0 {
			unused = slices.Delete(unused, i, i+1)
			name = filepath.Join("problems", filepath.Base(problem.Patch))
		} else if problem.CleanPatch == "" {
			continue
		}
		patches = append(patches, filepath.Join(t.Dir, "key", name))
	}
	if len(unused) > 0 {
		return nil, fmt.Errorf("task %s has no problem %v", t.ID, unused)
	}
	if variant.Solution {
		patches = append(patches, filepath.Join(t.Dir, "key", "solution.patch"))
	}
	return patches, nil
}

// AddHiddenTests copies key/tests/ to tests/ in dir, where every proof and the request's hidden tests run.
func (t Task) AddHiddenTests(dir string) error {
	return copyTree(filepath.Join(t.Dir, "key", "tests"), filepath.Join(dir, "tests"))
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, filepath.Dir(relative), repositoryName(entry.Name()))
		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(to, relative), 0o755)
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("%s is not a regular file", relative)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644|info.Mode().Perm()&0o111)
	})
}

// repositoryName undoes the .txt ending that keeps this repository's own tools from reading a task's files as theirs.
func repositoryName(name string) string {
	bare, stored := strings.CutSuffix(name, ".txt")
	special := []string{"go.mod", "package.json", "CLAUDE.md", "AGENTS.md"}
	if stored && (slices.Contains(special, bare) || strings.HasSuffix(bare, "_test.go")) {
		return bare
	}
	return name
}

type gitIn struct {
	ctx context.Context
	dir string
	// index is a file to use in place of the repository's own index, when set.
	index string
}

func (g gitIn) commitAll() error {
	for _, args := range [][]string{
		{"init", "--quiet", "--initial-branch=main"}, {"add", "--all", "--force"},
		{"commit", "--quiet", "--no-verify", "--message=Current state"},
	} {
		if err := g.run(args...); err != nil {
			return err
		}
	}
	exclude := filepath.Join(g.dir, ".git", "info", "exclude")
	return os.WriteFile(exclude, []byte("node_modules/\n"), 0o644)
}

func (g gitIn) run(args ...string) error { return g.runWith(nil, args...) }

func (g gitIn) runWith(input io.Reader, args ...string) error {
	command := g.command(args...)
	command.Stdin = input
	if output, err := command.CombinedOutput(); err != nil {
		return fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(string(output)))
	}
	return nil
}

func (g gitIn) command(args ...string) *exec.Cmd {
	command := exec.CommandContext(g.ctx, "git", args...)
	command.Dir = g.dir
	date := "2026-12-01T09:00:00Z"
	command.Env = []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + os.DevNull, "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=dev", "GIT_AUTHOR_EMAIL=dev@localhost", "GIT_AUTHOR_DATE=" + date,
		"GIT_COMMITTER_NAME=dev", "GIT_COMMITTER_EMAIL=dev@localhost", "GIT_COMMITTER_DATE=" + date,
	}
	if g.index != "" {
		command.Env = append(command.Env, "GIT_INDEX_FILE="+g.index)
	}
	return command
}
