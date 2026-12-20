package conformance

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func posixCaseJSON(requires, files, links string) string {
	return `{"description": "A tree with names that hold a backslash or a colon.", "min_spec_version": "0.3.0",
  "requires": ` + requires + `, "files": ` + files + `, "links": ` + links + `}`
}

const posixFiles = `[{"path": "docs\\shared.md", "content": ""}, {"path": "C:x.md", "content": ""}]`

const posixLinks = `[{"path": "docs/alias.md", "target": "../docs\\shared.md"}, {"path": "notes.md", "target": "C:x.md"}]`

var posixReport = walkedTreeReport([]string{"C:x.md", "docs/alias.md", "docs\\shared.md", "notes.md"})

var _ = Describe("names a case declares with a backslash or a colon (consensus panel Q17)", func() {
	var casesRoot string

	BeforeEach(func() {
		casesRoot = GinkgoT().TempDir()
	})

	When("the platform's file system holds such a name, as Linux and macOS do", func() {
		It("stages each name and each link text literally, and the case passes in both stages", func() {
			caseDir := plantCase(casesRoot, "posix-names", map[string]string{
				"case.json":     posixCaseJSON(`["symlinks", "posix_names"]`, posixFiles, posixLinks),
				"expected.json": posixReport,
			})
			options := plantedOptions()
			options.posixNames = true

			result := runCase(caseDir, options)

			Expect(result.failures).To(BeEmpty())
			Expect(result.stagesRun).To(Equal([]string{stageNameMapFS, stageNameOSFS}))
		})
	})

	When("the platform cannot hold such a name, as Windows cannot", func() {
		It("runs the fstest.MapFS stage, reports the osfs stage as unsupported, and stays conformant", func() {
			caseDir := plantCase(casesRoot, "posix-names", map[string]string{
				"case.json":     posixCaseJSON(`["symlinks", "posix_names"]`, posixFiles, posixLinks),
				"expected.json": posixReport,
			})
			options := plantedOptions()
			options.posixNames = false

			result := runCase(caseDir, options)

			Expect(result.failures).To(BeEmpty())
			Expect(result.stagesRun).To(Equal([]string{stageNameMapFS}))
			Expect(result.stagesUnsupported).To(Equal([]string{stageNameOSFS}))
		})
	})

	When("a case declares such names only in files, with no links", func() {
		It("stages them literally and runs both stages, needing no symbolic links", func() {
			caseDir := plantCase(casesRoot, "posix-files", map[string]string{
				"case.json":     posixCaseJSON(`["posix_names"]`, posixFiles, `[]`),
				"expected.json": walkedTreeReport([]string{"C:x.md", "docs\\shared.md"}),
			})
			options := plantedOptions()
			options.posixNames = true
			options.linksSupported = false

			result := runCase(caseDir, options)

			Expect(result.failures).To(BeEmpty())
			Expect(result.stagesRun).To(Equal([]string{stageNameMapFS, stageNameOSFS}))
		})
	})

	When("a case's capability does not match its names", func() {
		DescribeTable("rejects it, naming the problem",
			func(requires, files, links, reason string) {
				caseDir := plantCase(casesRoot, "posix-mismatch", map[string]string{
					"case.json": posixCaseJSON(requires, files, links), "expected.json": posixReport,
				})

				expectCaseRejected(caseDir, reason)
			},
			Entry("a file name with a backslash and no capability", `["symlinks"]`, posixFiles, posixLinks,
				`case.json declares a name or link text with "\" or ":" but does not require "posix_names"`),
			Entry("only a link text with a colon", `["symlinks"]`, `[{"path": "a.md", "content": ""}]`,
				`[{"path": "l.md", "target": "D:gone.md"}]`,
				`case.json declares a name or link text with "\" or ":" but does not require "posix_names"`),
			Entry("only a file path with a backslash", `["symlinks"]`, `[{"path": "docs\\a.md", "content": ""}]`,
				`[{"path": "l.md", "target": "docs\\a.md"}]`,
				`case.json declares a name or link text with "\" or ":" but does not require "posix_names"`),
			Entry("only a file path with a colon, and no links", `[]`, `[{"path": "C:a.md", "content": ""}]`, `[]`,
				`case.json declares a name or link text with "\" or ":" but does not require "posix_names"`),
			Entry("only a link's own path with a colon", `["symlinks"]`, `[{"path": "a.md", "content": ""}]`,
				`[{"path": "l:a.md", "target": "a.md"}]`,
				`case.json declares a name or link text with "\" or ":" but does not require "posix_names"`),
			Entry("the capability with no such name", `["symlinks", "posix_names"]`, `[{"path": "a.md", "content": ""}]`,
				`[{"path": "l.md", "target": "a.md"}]`,
				`case.json requires "posix_names" but declares no name or link text with "\" or ":"`),
		)
	})
})
