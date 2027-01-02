package reviewhost_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// repository is a real Git repository on disk, used as the checkout, the study branch or the results' remote.
type repository struct{ dir string }

func newRepository() repository {
	GinkgoHelper()
	r := repository{dir: GinkgoT().TempDir()}
	r.git("init", "--quiet", "--initial-branch=main")
	r.git("config", "user.name", "dev")
	r.git("config", "user.email", "dev@localhost")
	return r
}

func (r repository) git(args ...string) string {
	GinkgoHelper()
	command := exec.Command("git", args...)
	command.Dir = r.dir
	output, err := command.CombinedOutput()
	Expect(err).NotTo(HaveOccurred(), "git %v: %s", args, output)
	return strings.TrimSpace(string(output))
}

func (r repository) path(name string) string { return filepath.Join(r.dir, filepath.FromSlash(name)) }

func (r repository) write(name, content string) {
	GinkgoHelper()
	Expect(os.MkdirAll(filepath.Dir(r.path(name)), 0o755)).To(Succeed())
	Expect(os.WriteFile(r.path(name), []byte(content), 0o644)).To(Succeed())
}

func (r repository) commit(message string, files map[string]string) string {
	GinkgoHelper()
	for name, content := range files {
		r.write(name, content)
	}
	r.git("add", "--all")
	r.git("commit", "--quiet", "--message", message)
	return r.git("rev-parse", "HEAD")
}
