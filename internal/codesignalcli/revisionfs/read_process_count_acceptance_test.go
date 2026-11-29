package revisionfs

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lousy-agents/coach/internal/codesignalcli/gitrepo"
	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const filesInTheLargeRevision = 40

func commitFilesNamed(dir string, names []string) string {
	GinkgoHelper()
	for _, name := range names {
		Expect(os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, name), []byte("package p\n\nconst Name = \""+name+"\"\n"), 0o644)).To(Succeed())
	}
	gitfixture.Git(GinkgoT(), dir, "add", "--all")
	gitfixture.Git(GinkgoT(), dir, "commit", "-m", "files")
	return strings.TrimSpace(gitfixture.Git(GinkgoT(), dir, "rev-parse", "HEAD"))
}

func countGitChildren() *int {
	started := 0
	original := snapshotGitCommandContext
	snapshotGitCommandContext = func(ctx context.Context, dir string, args ...string) *exec.Cmd {
		started++
		return gitrepo.ReadCommandContext(ctx, dir, args...)
	}
	DeferCleanup(func() { snapshotGitCommandContext = original })
	return &started
}

func gitChildrenStartedToRead(dir, revision string, names []string) int {
	GinkgoHelper()
	started := countGitChildren()

	fsys, err := New(dir, revision)
	Expect(err).NotTo(HaveOccurred())
	for _, name := range names {
		_, err := fs.ReadFile(fsys, name)
		Expect(err).NotTo(HaveOccurred())
	}
	return *started
}

var _ = Describe("reading the files of a revision through its file system (GitHub issue #976)", func() {
	When("a revision holds many files and a caller reads some of them or all of them", func() {
		It("starts the same number of git processes for each, a number that no file adds to", func() {
			dir := gitfixture.Init(GinkgoT())
			var names []string
			for i := 0; i < filesInTheLargeRevision; i++ {
				names = append(names, fmt.Sprintf("pkg/p%02d/file.go", i))
			}
			revision := commitFilesNamed(dir, names)

			fewRead := gitChildrenStartedToRead(dir, revision, names[:3])
			allRead := gitChildrenStartedToRead(dir, revision, names)

			Expect(allRead).To(Equal(fewRead), "reading %d files started %d git processes and reading 3 started %d", len(names), allRead, fewRead)
			Expect(allRead).To(BeNumerically("<=", 2), "one process lists the tree and one reads the files")
		})
	})
})
