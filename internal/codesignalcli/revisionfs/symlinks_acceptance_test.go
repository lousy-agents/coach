package revisionfs

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a revision's symbolic links", func() {
	It("are named as symbolic links, while a regular file and a path the revision does not hold are not", func() {
		dir := gitfixture.Init(GinkgoT())
		gitfixture.CommitFile(GinkgoT(), dir, "real/tsconfig.json", "{}\n")
		Expect(os.MkdirAll(filepath.Join(dir, "pkg"), 0o755)).To(Succeed())
		Expect(os.Symlink("../real/tsconfig.json", filepath.Join(dir, "pkg", "tsconfig.json"))).To(Succeed())
		Expect(os.Symlink("../real", filepath.Join(dir, "pkg", "linkdir"))).To(Succeed())
		for _, args := range [][]string{{"add", "pkg"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "links"}} {
			command := exec.Command("git", args...)
			command.Dir = dir
			output, err := command.CombinedOutput()
			Expect(err).NotTo(HaveOccurred(), "%s", output)
		}
		head := exec.Command("git", "rev-parse", "HEAD")
		head.Dir = dir
		sha, err := head.Output()
		Expect(err).NotTo(HaveOccurred())

		fsys, err := New(dir, string(sha[:len(sha)-1]))
		Expect(err).NotTo(HaveOccurred())
		defer Release(fsys)
		links := fsys.(interface{ IsSymlink(string) bool })

		Expect(links.IsSymlink("pkg/tsconfig.json")).To(BeTrue())
		Expect(links.IsSymlink("pkg/linkdir")).To(BeTrue())
		Expect(links.IsSymlink("real/tsconfig.json")).To(BeFalse())
		Expect(links.IsSymlink("pkg/linkdir/tsconfig.json")).To(BeFalse(), "git lists no entry through a link")
	})
})
