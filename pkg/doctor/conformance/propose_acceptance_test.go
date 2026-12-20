package conformance

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("proposing reports for review", func() {
	var proposeCasesRoot string

	BeforeEach(func() {
		proposeCasesRoot = GinkgoT().TempDir()
		plantCase(proposeCasesRoot, "reviewed", map[string]string{
			"case.json": oneFileCaseJSON, "repo/CLAUDE.md": "# Rules\n", "expected.json": "maintainer's reviewed bytes\n",
		})
		plantCase(proposeCasesRoot, "new-case", map[string]string{
			"case.json": emptyTreeCaseJSON,
		})
	})

	When("it writes to a scratch folder", func() {
		It("writes each case's current report there as report.json", func() {
			scratch := GinkgoT().TempDir()

			Expect(proposeReports(proposeCasesRoot, scratch, plantedOptions())).To(Succeed())

			Expect(os.ReadFile(filepath.Join(scratch, "reviewed", "report.json"))).To(Equal([]byte(uncheckedTreeReport)))
			Expect(os.ReadFile(filepath.Join(scratch, "new-case", "report.json"))).To(Equal([]byte(emptyTreeReport)))
		})

		It("never changes expected.json and never writes a file of that name", func() {
			scratch := GinkgoT().TempDir()

			Expect(proposeReports(proposeCasesRoot, scratch, plantedOptions())).To(Succeed())

			Expect(os.ReadFile(filepath.Join(proposeCasesRoot, "reviewed", "expected.json"))).To(Equal([]byte("maintainer's reviewed bytes\n")))
			Expect(filepath.Join(proposeCasesRoot, "new-case", "expected.json")).NotTo(BeAnExistingFile())
			Expect(filepath.Join(scratch, "reviewed", "expected.json")).NotTo(BeAnExistingFile())
		})

		It("still writes the other cases' reports when one case cannot run, and names the one that failed", func() {
			plantCase(proposeCasesRoot, "broken", map[string]string{"case.json": "{"})
			scratch := GinkgoT().TempDir()

			err := proposeReports(proposeCasesRoot, scratch, plantedOptions())

			Expect(err).To(MatchError(ContainSubstring(`case "broken"`)))
			Expect(filepath.Join(scratch, "reviewed", "report.json")).To(BeAnExistingFile())
		})
	})

	When("the scratch folder would put proposed reports inside the cases", func() {
		DescribeTable("refuses it and writes nothing",
			func(scratchUnderCases func(string) string) {
				scratch := scratchUnderCases(proposeCasesRoot)

				err := proposeReports(proposeCasesRoot, scratch, plantedOptions())

				Expect(err).To(MatchError(ContainSubstring("refuses to write inside the cases folder")))
				Expect(filepath.Join(proposeCasesRoot, "reviewed", "report.json")).NotTo(BeAnExistingFile())
				Expect(filepath.Join(proposeCasesRoot, "reviewed", "reviewed")).NotTo(BeAnExistingFile())
			},
			Entry("the cases folder itself", func(root string) string { return root }),
			Entry("a case's own folder", func(root string) string { return filepath.Join(root, "reviewed") }),
			Entry("a folder reached through a link into the cases", func(root string) string {
				link := filepath.Join(GinkgoT().TempDir(), "into-cases")
				Expect(os.Symlink(root, link)).To(Succeed())
				return link
			}),
		)
	})

	When("the scratch folder is the cases folder's parent, which is outside it but not empty", func() {
		It("refuses it as not empty rather than as inside the cases", func() {
			parent := GinkgoT().TempDir()
			nestedCases := filepath.Join(parent, "cases")
			plantCase(nestedCases, "new-case", map[string]string{"case.json": emptyTreeCaseJSON})

			err := proposeReports(nestedCases, parent, plantedOptions())

			Expect(err).To(MatchError(ContainSubstring("must be empty")))
		})
	})

	When("the scratch folder does not exist yet", func() {
		It("creates it and writes there", func() {
			scratch := filepath.Join(GinkgoT().TempDir(), "new", "scratch")

			Expect(proposeReports(proposeCasesRoot, scratch, plantedOptions())).To(Succeed())

			Expect(filepath.Join(scratch, "reviewed", "report.json")).To(BeAnExistingFile())
		})
	})

	When("the scratch folder already holds something", func() {
		DescribeTable("refuses it, so a link planted there is never written through and no stale report sits beside a new one",
			func(plant func(scratch string)) {
				scratch := GinkgoT().TempDir()
				plant(scratch)

				err := proposeReports(proposeCasesRoot, scratch, plantedOptions())

				Expect(err).To(MatchError(ContainSubstring("must be empty")))
				Expect(os.ReadFile(filepath.Join(proposeCasesRoot, "reviewed", "expected.json"))).To(Equal([]byte("maintainer's reviewed bytes\n")))
				Expect(filepath.Join(proposeCasesRoot, "reviewed", "report.json")).NotTo(BeAnExistingFile())
			},
			Entry("a report.json linked to a case's expected.json", func(scratch string) {
				Expect(os.Mkdir(filepath.Join(scratch, "reviewed"), 0o755)).To(Succeed())
				Expect(os.Symlink(filepath.Join(proposeCasesRoot, "reviewed", "expected.json"), filepath.Join(scratch, "reviewed", "report.json"))).To(Succeed())
			}),
			Entry("a case's folder linked to the case itself", func(scratch string) {
				Expect(os.Symlink(filepath.Join(proposeCasesRoot, "reviewed"), filepath.Join(scratch, "reviewed"))).To(Succeed())
			}),
			Entry("a stale report from an earlier run", func(scratch string) {
				Expect(os.WriteFile(filepath.Join(scratch, "old.json"), []byte("{}\n"), 0o644)).To(Succeed())
			}),
		)
	})

	When("a link appears in the scratch folder after it was checked", func() {
		var scratch, target string
		var root *os.Root

		BeforeEach(func() {
			scratch = GinkgoT().TempDir()
			target = filepath.Join(GinkgoT().TempDir(), "expected.json")
			Expect(os.WriteFile(target, []byte("reviewed\n"), 0o644)).To(Succeed())
			var err error
			root, err = os.OpenRoot(scratch)
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(root.Close)
		})

		It("refuses to write a case's reports through a link in place of the case's folder", func() {
			Expect(os.Symlink(filepath.Dir(target), filepath.Join(scratch, "reviewed"))).To(Succeed())

			err := writeProposal(root, "reviewed", map[string][]byte{stageNameMapFS: []byte("proposed\n")})

			Expect(err).To(HaveOccurred())
			Expect(os.ReadFile(target)).To(Equal([]byte("reviewed\n")))
			Expect(filepath.Join(filepath.Dir(target), "report.json")).NotTo(BeAnExistingFile())
		})

		It("refuses to write a report through a link to another file in the scratch folder", func() {
			Expect(os.Mkdir(filepath.Join(scratch, "reviewed"), 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(scratch, "other.json"), []byte("kept\n"), 0o644)).To(Succeed())
			Expect(os.Symlink("../other.json", filepath.Join(scratch, "reviewed", "report.json"))).To(Succeed())

			err := writeNewFile(root, "reviewed/report.json", []byte("proposed\n"))

			Expect(err).To(HaveOccurred())
			Expect(os.ReadFile(filepath.Join(scratch, "other.json"))).To(Equal([]byte("kept\n")))
		})

		It("refuses to write a report through a link in place of the report", func() {
			Expect(os.Mkdir(filepath.Join(scratch, "reviewed"), 0o755)).To(Succeed())
			Expect(os.Symlink(target, filepath.Join(scratch, "reviewed", "report.json"))).To(Succeed())

			err := writeNewFile(root, "reviewed/report.json", []byte("proposed\n"))

			Expect(err).To(HaveOccurred())
			Expect(os.ReadFile(target)).To(Equal([]byte("reviewed\n")))
		})
	})

	When("the scratch folder is relative", func() {
		It("refuses it, because go test runs in the package folder and a relative path would land beside the cases", func() {
			Expect(proposeReports(proposeCasesRoot, "scratch", plantedOptions())).To(MatchError(ContainSubstring("must be an absolute path")))
		})
	})
})
