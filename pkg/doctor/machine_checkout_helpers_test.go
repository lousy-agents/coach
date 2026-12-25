package doctor_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// scriptedRepo is a git repository the test builds from a tree and commits, so each checkout a spec runs on is what
// git itself puts on disk for that commit, at a path and with settings the spec chooses (plan §11.2).
type scriptedRepo struct {
	base      string
	origin    string
	home      string
	templates string
}

// newScriptedRepo makes the folder a repository and its checkouts live in, so a spec can name a checkout's path before
// it writes the tree. The folder is absolute even under a relative TMPDIR, since a spec writes a checkout's path into
// an absolute @import.
func newScriptedRepo() scriptedRepo {
	base, err := filepath.Abs(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred(), "the temporary folder TMPDIR names cannot be made absolute")
	repo := scriptedRepo{
		base: base, origin: filepath.Join(base, "origin"), home: filepath.Join(base, "git-home"),
		templates: filepath.Join(base, "git-templates"),
	}
	Expect(os.MkdirAll(repo.home, 0o755)).To(Succeed())
	Expect(os.MkdirAll(repo.templates, 0o755)).To(Succeed())
	return repo
}

// commit writes tree as the repository's only commit. Ignored files are added too, so every checkout holds the whole
// tree, as a developer's machine holds its local, ignored files. Each of submodules is committed as git commits a
// submodule, a pinned commit at that path with no content, so a checkout holds an empty folder there.
func (r scriptedRepo) commit(tree fstest.MapFS, submodules ...string) scriptedRepo {
	Expect(os.MkdirAll(r.origin, 0o755)).To(Succeed())
	writeMapTree(r.origin, tree)
	r.git("-C", r.origin, "init", "-q")
	r.git("-C", r.origin, "add", "-A", "-f")
	for _, at := range submodules {
		r.git("-C", r.origin, "update-index", "--add", "--cacheinfo", "160000,"+strings.Repeat("1", 40)+","+at)
	}
	r.git("-C", r.origin, "-c", "user.name=doctor", "-c", "user.email=doctor@example.invalid", "commit", "-q", "-m", "tree")
	return r
}

// checkoutPath is where checkout puts the checkout it names, so a tree can hold that path before it is committed.
func (r scriptedRepo) checkoutPath(at ...string) string {
	return filepath.Join(append([]string{r.base, "checkouts"}, at...)...)
}

// checkout clones the repository to checkoutPath(at...). With crlf, git converts every text file's line endings to
// CRLF as it writes it, as core.autocrlf=true does on a developer's Windows machine.
func (r scriptedRepo) checkout(crlf bool, at ...string) string {
	dir := r.checkoutPath(at...)
	Expect(os.MkdirAll(filepath.Dir(dir), 0o755)).To(Succeed())
	autocrlf := "core.autocrlf=false"
	if crlf {
		autocrlf = "core.autocrlf=true"
	}
	r.git("clone", "-q", "-c", autocrlf, "-c", "core.symlinks=true", r.origin, dir)
	return dir
}

// git runs git with no system or global config, no system gitattributes, no template directory (so no hook the
// machine installs runs) and an empty HOME and XDG_CONFIG_HOME of its own, so nothing of the machine or its user shapes
// the repository or its checkouts. A system gitattributes file such as `* text eol=crlf` would otherwise make the LF
// checkouts CRLF.
func (r scriptedRepo) git(args ...string) {
	cmd := exec.Command("git", append([]string{"-c", "init.defaultBranch=main"}, args...)...)
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "HOME=" + r.home, "XDG_CONFIG_HOME=" + r.home, "LC_ALL=C",
		"GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_ATTR_NOSYSTEM=1", "GIT_TEMPLATE_DIR=" + r.templates,
	}
	out, err := cmd.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), string(out))
}
