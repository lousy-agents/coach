package doctor_test

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// ignoreRepo is a tree with its .gitignore files, and the exclude content a caller may pass beside it.
type ignoreRepo struct {
	tree           fstest.MapFS
	infoExclude    string
	globalExcludes string
}

// stagedRepo is an ignoreRepo written to disk as a git repository, so git can be asked about it.
type stagedRepo struct {
	dir     string
	home    string
	exclude string
}

// stageIgnoreRepo writes repo below a new temporary folder, makes it a git repository and writes its info/exclude.
// git's own HOME and XDG_CONFIG_HOME are empty folders beside it, so no ignore file of the machine's user applies.
func stageIgnoreRepo(repo ignoreRepo) stagedRepo {
	base := GinkgoT().TempDir()
	staged := stagedRepo{dir: filepath.Join(base, "repo"), home: filepath.Join(base, "home")}
	Expect(os.MkdirAll(staged.dir, 0o755)).To(Succeed())
	Expect(os.MkdirAll(staged.home, 0o755)).To(Succeed())
	writeMapTree(staged.dir, repo.tree)
	staged.git("init", "-q")
	Expect(os.WriteFile(filepath.Join(staged.dir, ".git", "info", "exclude"), []byte(repo.infoExclude), 0o644)).To(Succeed())
	if repo.globalExcludes != "" {
		staged.exclude = filepath.Join(base, "global-excludes")
		Expect(os.WriteFile(staged.exclude, []byte(repo.globalExcludes), 0o644)).To(Succeed())
	}
	return staged
}

// gitEnv is the whole environment git runs with: no system or global config, an empty HOME and XDG_CONFIG_HOME, and
// nothing else from the test's own environment but PATH.
func (s stagedRepo) gitEnv() []string {
	return []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + s.home, "XDG_CONFIG_HOME=" + s.home, "LC_ALL=C",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null",
	}
}

func (s stagedRepo) gitCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("git", append([]string{"-C", s.dir}, args...)...)
	cmd.Env = s.gitEnv()
	return cmd
}

func (s stagedRepo) git(args ...string) {
	out, err := s.gitCommand(args...).CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(out))
}

// gitIgnored asks `git check-ignore --no-index` which of paths are ignored. Its exit status 1 means none is.
func (s stagedRepo) gitIgnored(paths []string) map[string]bool {
	args := []string{}
	if s.exclude != "" {
		args = append(args, "-c", "core.excludesFile="+s.exclude)
	}
	cmd := s.gitCommand(append(args, "check-ignore", "--no-index", "--stdin", "-z")...)
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\x00") + "\x00")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		err = nil
	}
	Expect(err).NotTo(HaveOccurred(), stderr.String())
	ignored := map[string]bool{}
	for _, p := range strings.Split(stdout.String(), "\x00") {
		if p != "" {
			ignored[p] = true
		}
	}
	return ignored
}

// repoPaths lists every path in tree, folders it implies included, in byte order.
func repoPaths(tree fstest.MapFS) []string {
	paths := map[string]bool{}
	for name := range tree {
		for p := name; p != "."; p = path.Dir(p) {
			paths[p] = true
		}
	}
	return slices.Sorted(maps.Keys(paths))
}

// isRepoDir reports whether p is a folder of tree: one it lists as a folder, or one a path below it implies.
func isRepoDir(tree fstest.MapFS, p string) bool {
	if file, found := tree[p]; found {
		return file.Mode.IsDir()
	}
	return true
}

// admittedFiles are the files and links to files of tree that git does not ignore, which a walk with the tree's own
// ignore rules admits: links to folders aside, which a tree for this comparison holds none of.
func admittedFiles(tree fstest.MapFS, ignored map[string]bool) []string {
	admitted := []string{}
	for _, name := range slices.Sorted(maps.Keys(tree)) {
		file := tree[name]
		if file.Mode.IsDir() || ignored[name] || (file.Mode&fs.ModeSymlink != 0 && !linksToFile(tree, name)) {
			continue
		}
		admitted = append(admitted, name)
	}
	return admitted
}

// linksToFile reports whether the link at name in tree leads, one hop and inside the tree, to a regular file.
func linksToFile(tree fstest.MapFS, name string) bool {
	target, found := tree[path.Join(path.Dir(name), string(tree[name].Data))]
	return found && target.Mode.IsRegular()
}
