package conformance

import (
	"io/fs"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func declaredFilesCaseJSON(files string) string {
	return `{
  "description": "A tree with declared files.",
  "min_spec_version": "0.1.0",
  "files": ` + files + `
}
`
}

var _ = Describe("files a case declares by name", func() {
	var casesRoot string

	BeforeEach(func() {
		casesRoot = GinkgoT().TempDir()
	})

	When("a case declares files that git or a module zip cannot carry", func() {
		It("stages them in both stages with their exact names and bytes", func() {
			caseDir := plantCase(casesRoot, "declared", map[string]string{
				"case.json": `{
  "description": "x",
  "min_spec_version": "0.1.0",
  "requires": ["symlinks"],
  "files": [
    {"path": "cafe\u0301.md", "content": "nfd\n"},
    {"path": "vendor/pkg/a.go", "content": "package pkg\n"},
    {"path": "bin.dat", "content_base64": "/wA="}
  ],
  "links": [{"path": "A.md", "target": "vendor/pkg/../../CLAUDE.md"}]
}`,
				"repo/CLAUDE.md": "# Rules\n", "expected.json": uncheckedTreeReport,
			})
			loaded := loadPlanted(caseDir)

			mapFS := stageMapFS(loaded)
			disk, err := stageOSFSTree(loaded, GinkgoT().TempDir())
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(disk.Close)

			for _, fsys := range []fs.FS{mapFS, disk} {
				Expect(fs.ReadFile(fsys, "cafe\u0301.md")).To(Equal([]byte("nfd\n")))
				Expect(fs.ReadFile(fsys, "vendor/pkg/a.go")).To(Equal([]byte("package pkg\n")))
				Expect(fs.ReadFile(fsys, "bin.dat")).To(Equal([]byte{0xff, 0x00}))
				Expect(fs.ReadFile(fsys, "A.md")).To(Equal([]byte("# Rules\n")))
			}
		})

		It("passes a case whose whole tree is declared, with no repo/ folder", func() {
			caseDir := plantCase(casesRoot, "only-declared", map[string]string{
				"case.json":     declaredFilesCaseJSON(`[{"path": "CLAUDE.md", "content": "# Rules\n"}]`),
				"expected.json": uncheckedTreeReport,
			})

			expectCasePasses(caseDir, stageNameMapFS)
		})
	})

	When("a declared file cannot be staged as written", func() {
		DescribeTable("rejects the case, naming the file",
			func(files, reason string) {
				caseDir := plantCase(casesRoot, "bad-file", map[string]string{
					"case.json": `{"description": "x", "min_spec_version": "0.1.0", "requires": ["symlinks"],
  "links": [{"path": "L", "target": "docs"}], "files": ` + files + `}`,
					"repo/CLAUDE.md": "# Rules\n", "repo/docs/a.md": "a\n", "expected.json": uncheckedTreeReport,
				})

				expectCaseRejected(caseDir, reason)
			},
			Entry("the root as its path", `[{"path": ".", "content": ""}]`, `file path "." is not a valid repo-relative path`),
			Entry("a path that is not a valid fs.FS name", `[{"path": "./x.md", "content": ""}]`, `file path "./x.md" is not a valid repo-relative path`),
			Entry("a path a committed file has", `[{"path": "CLAUDE.md", "content": ""}]`, `file "CLAUDE.md" collides with a file, folder or link in the case`),
			Entry("a path a committed folder has", `[{"path": "docs", "content": ""}]`, `file "docs" collides with a file, folder or link in the case`),
			Entry("a path a link has", `[{"path": "L", "content": ""}]`, `file "L" collides with a file, folder or link in the case`),
			Entry("a path below a committed file", `[{"path": "CLAUDE.md/x", "content": ""}]`, `file "CLAUDE.md/x" is below a file or a link`),
			Entry("a path below a link", `[{"path": "L/x", "content": ""}]`, `file "L/x" is below a file or a link`),
			Entry("a path below another declared file", `[{"path": "a", "content": ""}, {"path": "a/b", "content": ""}]`, `file "a/b" is below a file or a link`),
			Entry("a path declared twice", `[{"path": "x", "content": ""}, {"path": "x", "content": ""}]`, `file "x" is declared twice`),
			Entry("both kinds of content", `[{"path": "x", "content": "", "content_base64": ""}]`, `file "x" sets both content and content_base64`),
			Entry("no content at all", `[{"path": "x"}]`, `file "x" sets neither content nor content_base64`),
			Entry("content_base64 that is not base64", `[{"path": "x", "content_base64": "%%%"}]`, `file "x" has content_base64 that is not base64`),
		)

		DescribeTable("rejects names that differ only in case or Unicode form, which macOS and Windows treat as one",
			func(caseJSON string, extra map[string]string, reason string) {
				files := map[string]string{"case.json": caseJSON, "repo/CLAUDE.md": "# Rules\n", "repo/docs/a.md": "a\n", "repo/s.md": "s\n", "expected.json": uncheckedTreeReport}
				for rel, content := range extra {
					files[rel] = content
				}
				caseDir := plantCase(casesRoot, "folded", files)

				expectCaseRejected(caseDir, reason)
			},
			Entry("a declared file beside a committed one", declaredFilesCaseJSON(`[{"path": "claude.md", "content": ""}]`), nil,
				`"claude.md" differs only in case or Unicode form from "CLAUDE.md"`),
			Entry("a declared file beside a committed folder", declaredFilesCaseJSON(`[{"path": "Docs/x.md", "content": ""}]`), nil,
				`"Docs" differs only in case or Unicode form from "docs"`),
			Entry("a declared long s beside a committed s, which only full case folding joins", declaredFilesCaseJSON(`[{"path": "ſ.md", "content": ""}]`), nil,
				`"ſ.md" differs only in case or Unicode form from "s.md"`),
			Entry("declared NFC and NFD forms of one name", declaredFilesCaseJSON(`[{"path": "café.md", "content": ""}, {"path": "café.md", "content": ""}]`), nil,
				`differs only in case or Unicode form from`),
			Entry("a link beside a committed file", linkCaseJSON(`[{"path": "claude.md", "target": "docs/a.md"}]`), nil,
				`"claude.md" differs only in case or Unicode form from "CLAUDE.md"`),
			Entry("a link whose target names a file by another case", linkCaseJSON(`[{"path": "A.md", "target": "claude.md"}]`), nil,
				`link "A.md" names "claude.md", which differs only in case or Unicode form from "CLAUDE.md"`),
		)

		It("rejects declared files in an empty-tree case", func() {
			caseDir := plantCase(casesRoot, "empty-declared", map[string]string{
				"case.json":     `{"description": "x", "min_spec_version": "0.1.0", "empty_tree": true, "files": [{"path": "x", "content": ""}]}`,
				"expected.json": emptyTreeReport,
			})

			expectCaseRejected(caseDir, `case "empty-declared" sets empty_tree but declares files`)
		})
	})
})
