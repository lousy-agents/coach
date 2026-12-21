package conformance

import (
	"io/fs"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func nonUTF8CaseJSON(requires, files, links string) string {
	return `{"description": "A tree with names that are not UTF-8.", "min_spec_version": "0.4.0",
  "requires": ` + requires + `, "files": ` + files + `, "links": ` + links + `}`
}

const badBytesFiles = `[
  {"path_base64": "ZG9jcy9h/y5tZA==", "content": ""},
  {"path_base64": "ZG9jcy9h/i5tZA==", "content": ""},
  {"path": "docs/ok.md", "content": ""}
]`

var badBytesReport = walkedTreeReport([]string{"docs/ok.md"},
	doctor.Notice{Code: doctor.NoticeNameNotUTF8, Path: "docs", Detail: doctor.NoticeDetail{Count: 2}})

var _ = Describe("names a case declares by their bytes, which are not UTF-8", func() {
	var casesRoot string

	BeforeEach(func() {
		casesRoot = GinkgoT().TempDir()
	})

	When("the platform can hold such a name", func() {
		It("stages each name with its exact bytes in both stages, and the case passes in both", func() {
			caseDir := plantCase(casesRoot, "bad-bytes", map[string]string{
				"case.json":     nonUTF8CaseJSON(`["non_utf8_names"]`, badBytesFiles, `[]`),
				"expected.json": badBytesReport,
			})
			options := plantedOptions()
			options.nonUTF8Names = true
			loaded := loadPlanted(caseDir)
			disk, err := stageOSFSTree(loaded, GinkgoT().TempDir())
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(disk.Close)

			for _, fsys := range []fs.FS{stageMapFS(loaded), disk} {
				entries, err := fs.ReadDir(fsys, "docs")
				Expect(err).NotTo(HaveOccurred())
				names := []string{}
				for _, entry := range entries {
					names = append(names, entry.Name())
				}
				Expect(names).To(ConsistOf("a\xfe.md", "a\xff.md", "ok.md"))
			}
			result := runCase(caseDir, options)
			Expect(result.failures).To(BeEmpty())
			Expect(result.stagesRun).To(Equal([]string{stageNameMapFS, stageNameOSFS}))
		})

		It("stages a link declared by its bytes as a link", func() {
			caseDir := plantCase(casesRoot, "bad-link", map[string]string{
				"case.json": nonUTF8CaseJSON(`["symlinks", "non_utf8_names"]`, `[{"path": "docs/ok.md", "content": ""}]`,
					`[{"path_base64": "ZG9jcy9s/y5tZA==", "target": "ok.md"}]`),
				"expected.json": walkedTreeReport([]string{"docs/ok.md"}, doctor.Notice{
					Code: doctor.NoticeUnreadableDirectory, Path: "docs", Incomplete: true,
					Detail: doctor.NoticeDetail{Reason: doctor.ReasonNonUTF8Name},
				}),
			})
			options := plantedOptions()
			options.nonUTF8Names = true

			result := runCase(caseDir, options)

			Expect(result.failures).To(BeEmpty())
			Expect(result.stagesRun).To(Equal([]string{stageNameMapFS, stageNameOSFS}))
		})
	})

	When("the platform cannot hold such a name, as macOS and Windows cannot", func() {
		It("runs the fstest.MapFS stage, reports the osfs stage as unsupported, and stays conformant", func() {
			caseDir := plantCase(casesRoot, "bad-bytes", map[string]string{
				"case.json":     nonUTF8CaseJSON(`["non_utf8_names"]`, badBytesFiles, `[]`),
				"expected.json": badBytesReport,
			})
			options := plantedOptions()
			options.nonUTF8Names = false

			result := runCase(caseDir, options)

			Expect(result.failures).To(BeEmpty())
			Expect(result.stagesRun).To(Equal([]string{stageNameMapFS}))
			Expect(result.stagesUnsupported).To(Equal([]string{stageNameOSFS}))
			Expect(result.stagesSkipped).To(BeEmpty())
			Expect(nonConformance(casesRoot, true)).To(BeEmpty())
		})
	})

	When("a name is declared by its bytes in a way the runner cannot trust", func() {
		DescribeTable("rejects the case, naming the problem",
			func(requires, files, reason string) {
				caseDir := plantCase(casesRoot, "bad-name", map[string]string{
					"case.json": nonUTF8CaseJSON(requires, files, `[]`), "expected.json": badBytesReport,
				})

				expectCaseRejected(caseDir, reason)
			},
			Entry("both path and path_base64", `["non_utf8_names"]`, `[{"path": "x", "path_base64": "ZG9jcy9h/y5tZA==", "content": ""}]`,
				`file "x" sets both path and path_base64`),
			Entry("path_base64 that is not base64", `["non_utf8_names"]`, `[{"path_base64": "%%%", "content": ""}]`,
				`a file's path_base64 "%%%" is not base64`),
			Entry("path_base64 that is valid UTF-8, which path declares readably", `[]`, `[{"path_base64": "b2subWQ=", "content": ""}]`,
				`file "ok.md" is valid UTF-8; declare it with path`),
			Entry("such a name without the capability", `[]`, `[{"path_base64": "ZG9jcy9h/y5tZA==", "content": ""}]`,
				`case.json declares a name that is not UTF-8 but does not require "non_utf8_names"`),
			Entry("the capability without such a name", `["non_utf8_names"]`, `[{"path": "ok.md", "content": ""}]`,
				`case.json requires "non_utf8_names" but declares no name that is not UTF-8`),
		)
	})
})
