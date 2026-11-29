package codesignalcli

import (
	"io/fs"
	"os"
	"path/filepath"

	"github.com/lousy-agents/coach/internal/codesignalcli/internal/gitfixture"
	"github.com/lousy-agents/coach/internal/codesignalcli/revisionfs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	filteredAttributes = "crlf.go text eol=crlf\nrot.go filter=rot\n"
	rot13              = "tr a-z n-za-m"
	committedGoSource  = "package p\n\nconst Name = \"committed\"\n"
	appendedLine       = "// edited\n"
)

// aCheckoutOf rewrites name in the working tree by checking it out again, so that the repository's attributes and
// filters convert it the way a clone of it would have.
func aCheckoutOf(dir, name string) {
	GinkgoHelper()
	Expect(os.Remove(filepath.Join(dir, name))).To(Succeed())
	gitfixture.Git(GinkgoT(), dir, "checkout", "--", name)
}

func appendToWorkingFile(dir, name, text string) {
	GinkgoHelper()
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_APPEND|os.O_WRONLY, 0)
	Expect(err).NotTo(HaveOccurred())
	_, err = file.WriteString(text)
	Expect(err).NotTo(HaveOccurred())
	Expect(file.Close()).To(Succeed())
}

func commitFilteredGoFiles() (dir, revision string) {
	GinkgoHelper()
	dir = gitfixture.Init(GinkgoT())
	gitfixture.Git(GinkgoT(), dir, "config", "filter.rot.smudge", rot13)
	gitfixture.Git(GinkgoT(), dir, "config", "filter.rot.clean", rot13)
	gitfixture.CommitFile(GinkgoT(), dir, ".gitattributes", filteredAttributes)
	gitfixture.CommitFile(GinkgoT(), dir, "plain.go", committedGoSource)
	gitfixture.CommitFile(GinkgoT(), dir, "crlf.go", committedGoSource)
	revision = gitfixture.CommitFile(GinkgoT(), dir, "rot.go", committedGoSource)
	for _, name := range []string{"crlf.go", "rot.go"} {
		aCheckoutOf(dir, name)
		appendToWorkingFile(dir, name, appendedLine)
	}
	return dir, revision
}

func blobOf(dir, revision, name string) []byte {
	GinkgoHelper()
	return []byte(gitfixture.Git(GinkgoT(), dir, "cat-file", "blob", revision+":"+name))
}

var _ = Describe("the bytes the worktree scan analyses for a file that git converts on checkout (GitHub issue #976)", func() {
	DescribeTable("the overlay holds the working tree's bytes of a changed file and the committed side holds the blob's",
		func(name string) {
			dir, revision := commitFilteredGoFiles()
			onDisk, err := os.ReadFile(filepath.Join(dir, name))
			Expect(err).NotTo(HaveOccurred())
			blob := blobOf(dir, revision, name)
			Expect(onDisk).NotTo(Equal(blob), "the fixture's checkout is converted, or this proves nothing")

			view := NewWorktreeView(ReadWorktreeStatus(dir, true))
			head, err := view.OpenHead(dir, revision)
			Expect(err).NotTo(HaveOccurred())
			committed, err := revisionfs.New(dir, revision)
			Expect(err).NotTo(HaveOccurred())

			Expect(fs.ReadFile(head, name)).To(Equal(onDisk), "the head side of a worktree scan reads the file as it is on disk")
			Expect(fs.ReadFile(committed, name)).To(Equal(blob), "the committed side reads the blob, which no filter has converted")
		},
		Entry("a file with a filter attribute", "rot.go"),
		Entry("a file checked out with CRLF line endings", "crlf.go"),
	)

	It("reads a file the working tree has not changed from the committed blob on both sides", func() {
		dir, revision := commitFilteredGoFiles()
		view := NewWorktreeView(ReadWorktreeStatus(dir, true))
		head, err := view.OpenHead(dir, revision)
		Expect(err).NotTo(HaveOccurred())

		Expect(fs.ReadFile(head, "plain.go")).To(Equal([]byte(committedGoSource)))
	})
})
