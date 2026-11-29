package revisionfs

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const filterAttributes = `*.crlf text eol=crlf
*.lf text eol=lf
*.stamp ident
*.upper diff=upper
*.rot filter=rot
*.bin binary
`

func gitShowOf(dir, revision, name string) ([]byte, error) {
	cmd := exec.Command("git", "-C", dir, "show", revision+":"+name)
	cmd.Env = gitfixture.CommitEnv
	return cmd.Output()
}

func expectReadsWhatGitShowPrints(fsys fs.FS, dir, revision, name string) {
	GinkgoHelper()
	want, showErr := gitShowOf(dir, revision, name)
	got, err := fs.ReadFile(fsys, name)

	Expect(err != nil).To(Equal(showErr != nil), "%s: git show failed with %v and the file system with %v", name, showErr, err)
	Expect(got).To(Equal(want), "%s", name)
}

func commitFilesUnderFilters(dir string) string {
	GinkgoHelper()
	for _, setting := range [][]string{
		{"core.autocrlf", "true"},
		{"diff.upper.textconv", "tr a-z A-Z <"},
		{"filter.rot.smudge", "tr a-z n-za-m"},
		{"filter.rot.clean", "cat"},
	} {
		gitfixture.Git(GinkgoT(), dir, "config", setting[0], setting[1])
	}
	Expect(os.WriteFile(filepath.Join(dir, ".gitattributes"), []byte(filterAttributes), 0o644)).To(Succeed())
	for name, contents := range map[string]string{
		"a.crlf":  "one\r\ntwo\r\n",
		"b.lf":    "one\r\ntwo\r\n",
		"c.stamp": "$Id$ and $Id: stale $\n",
		"d.upper": "lower case\n",
		"e.rot":   "hello\n",
		"f.bin":   "\x00\x01\r\n\xff",
	} {
		Expect(os.WriteFile(filepath.Join(dir, name), []byte(contents), 0o644)).To(Succeed())
	}
	gitfixture.Git(GinkgoT(), dir, "add", "--all")
	gitfixture.Git(GinkgoT(), dir, "commit", "-m", "files that attributes would change")
	return gitfixture.Git(GinkgoT(), dir, "rev-parse", "HEAD")[:40]
}

var _ = Describe("the bytes of a file read through the file system of a revision (GitHub issue #976)", func() {
	When("the repository's .gitattributes and configuration name filters, a text conversion or line-ending rules", func() {
		It("are the bytes git show prints, which no attribute has changed", func() {
			dir := gitfixture.Init(GinkgoT())
			revision := commitFilesUnderFilters(dir)
			fsys, err := New(dir, revision)
			Expect(err).NotTo(HaveOccurred())

			for _, name := range []string{".gitattributes", "a.crlf", "b.lf", "c.stamp", "d.upper", "e.rot", "f.bin"} {
				expectReadsWhatGitShowPrints(fsys, dir, revision, name)
			}
		})
	})

	When("a tracked path is a symbolic link or a submodule entry whose commit the repository holds", func() {
		It("is what git show prints for that path", func() {
			dir := gitfixture.Init(GinkgoT())
			gitfixture.CommitFile(GinkgoT(), dir, "target.txt", "target\n")
			gitfixture.CommitLink(GinkgoT(), dir, "link", "target.txt")
			revision := gitfixture.CommitGitlink(GinkgoT(), dir, "sub")
			fsys, err := New(dir, revision)
			Expect(err).NotTo(HaveOccurred())

			for _, name := range []string{"target.txt", "link", "sub"} {
				expectReadsWhatGitShowPrints(fsys, dir, revision, name)
			}
		})
	})
})
