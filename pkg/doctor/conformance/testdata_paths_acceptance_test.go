package conformance

import (
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func plantTestdata(rels []string) string {
	root := GinkgoT().TempDir()
	for _, rel := range rels {
		linkRel, isLink := strings.CutPrefix(rel, "link:")
		path := filepath.Join(root, filepath.FromSlash(linkRel))
		Expect(os.MkdirAll(filepath.Dir(path), 0o755)).To(Succeed())
		if isLink {
			Expect(os.Symlink("A.md", path)).To(Succeed())
		} else {
			Expect(os.WriteFile(path, nil, 0o644)).To(Succeed())
		}
	}
	return root
}

var _ = Describe("the paths committed under testdata", func() {
	It("are all paths a Go module zip and git will carry unchanged", func() {
		Expect(testdataPathProblems("testdata")).To(BeEmpty())
	})

	When("a committed path would break or change in a module zip", func() {
		DescribeTable("reports it as golang.org/x/mod/zip does",
			func(rels []string, reason string) {
				Expect(testdataPathProblems(plantTestdata(rels))).To(ContainElement(ContainSubstring(reason)))
			},
			Entry("an NFD name", []string{"cases/x/repo/cafe\u0301.md"}, "cases/x/repo/cafe\u0301.md is invalid in a module zip"),
			Entry("an emoji name", []string{"cases/x/repo/\U0001F600.md"}, "cases/x/repo/\U0001F600.md is invalid in a module zip"),
			Entry("names that differ only in case", []string{"cases/x/repo/A.md", "cases/x/repo/a.md"}, "is invalid in a module zip: case-insensitive file name collision"),
			Entry("a long s beside an s, which full case folding joins", []string{"cases/x/repo/s.md", "cases/x/repo/\u017f.md"}, "is invalid in a module zip: case-insensitive file name collision"),
			Entry("a file in a package below a vendor folder", []string{"cases/x/repo/vendor/pkg/a.go"}, "cases/x/repo/vendor/pkg/a.go is left out of a module zip"),
			Entry("a symbolic link", []string{"cases/x/repo/A.md", "link:cases/x/repo/B.md"}, "cases/x/repo/B.md is left out of a module zip"),
			Entry("a go.mod, which splits off a module", []string{"cases/x/repo/go.mod"}, "cases/x/repo is left out of a module zip: directory is in another module"),
			Entry("a go.mod spelt in another case", []string{"cases/x/repo/sub/Go.mod", "cases/x/repo/sub/a.md"}, "cases/x/repo/sub/a.md is left out of a module zip: file is in another module"),
			Entry("a version-control folder", []string{"cases/x/repo/.hg/x"}, "cases/x/repo/.hg is left out of a module zip: directory is a version control repository"),
		)

		It("reports nothing for names coach's module zip keeps, an NFC accent, an astral-plane letter and files directly in a vendor folder among them", func() {
			root := plantTestdata([]string{
				"cases/x/repo/caf\u00e9.md", "cases/x/repo/\U00020000.md",
				"cases/x/repo/vendor/AGENTS.md", "cases/x/repo/vendor/modules.txt",
			})

			Expect(testdataPathProblems(root)).To(BeEmpty())
		})
	})

	When("a committed path is one git would treat specially, or one that should never be committed", func() {
		DescribeTable("reports it",
			func(rels []string, reason string) {
				Expect(testdataPathProblems(plantTestdata(rels))).To(ContainElement(ContainSubstring(reason)))
			},
			Entry("a case's own .gitignore", []string{"cases/x/repo/.gitignore"}, "cases/x/repo/.gitignore would change what git keeps here; declare it in case.json's files"),
			Entry("a case's own .gitattributes", []string{"cases/x/repo/sub/.gitattributes"}, "cases/x/repo/sub/.gitattributes would change what git keeps here; declare it in case.json's files"),
			Entry("a .env file, which may hold real secrets", []string{"cases/x/repo/.env"}, "cases/x/repo/.env is a name for secrets or system clutter; declare a stand-in in case.json's files"),
			Entry("a macOS folder file", []string{"cases/x/repo/.DS_Store"}, "cases/x/repo/.DS_Store is a name for secrets or system clutter"),
			Entry("a Windows thumbnail file", []string{"cases/x/Thumbs.db"}, "cases/x/Thumbs.db is a name for secrets or system clutter"),
			Entry("an editor swap file", []string{"cases/x/repo/a.md.swp"}, "cases/x/repo/a.md.swp is a name for secrets or system clutter"),
			Entry("an editor backup file", []string{"cases/x/repo/a.md~"}, "cases/x/repo/a.md~ is a name for secrets or system clutter"),
			Entry("a file beside cases/", []string{"notes.md"}, "notes.md is outside cases/; testdata holds only cases/ and its .gitignore and .gitattributes"),
		)
	})
})
