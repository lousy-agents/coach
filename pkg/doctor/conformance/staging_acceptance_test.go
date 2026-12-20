package conformance

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing/fstest"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func loadPlanted(caseDir string) loadedCase {
	loaded, err := loadCase(caseDir)
	Expect(err).NotTo(HaveOccurred())
	return loaded
}

var _ = Describe("staging a case", func() {
	var caseDir string

	BeforeEach(func() {
		caseDir = plantCase(GinkgoT().TempDir(), "linked", map[string]string{
			"case.json": outsideRootCaseJSON(`[
    {"path": "AGENTS.md", "target": "CLAUDE.md"},
    {"path": "docs/shared.md", "target": "../../outside/shared.md"},
    {"path": "dangling.md", "target": "missing.md"}
  ]`),
			"repo/CLAUDE.md":    "# Rules\n",
			"repo/docs/a.md":    "a\n",
			"outside/shared.md": "shared\n",
			"expected.json":     uncheckedTreeReport,
		})
	})

	When("it builds an fstest.MapFS", func() {
		It("holds repo/'s files and each declared link as a link, and nothing from outside/", func() {
			fsys := stageMapFS(loadPlanted(caseDir))

			Expect(fs.ReadFile(fsys, "CLAUDE.md")).To(Equal([]byte("# Rules\n")))
			Expect(fs.ReadFile(fsys, "docs/a.md")).To(Equal([]byte("a\n")))
			Expect(fs.ReadLink(fsys, "AGENTS.md")).To(Equal("CLAUDE.md"))
			Expect(fs.ReadLink(fsys, "docs/shared.md")).To(Equal("../../outside/shared.md"))
			Expect(fs.ReadLink(fsys, "dangling.md")).To(Equal("missing.md"))
			Expect(fsys).NotTo(HaveKey("shared.md"))
			Expect(fsys).NotTo(HaveKey("outside/shared.md"))
		})
	})

	When("it builds a real folder opened with osfs", func() {
		It("writes repo/ as the scan root, outside/ beside it, and each declared link as a real link", func() {
			parent := GinkgoT().TempDir()

			fsys, err := stageOSFSTree(loadPlanted(caseDir), parent)
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(fsys.Close)

			Expect(fs.ReadFile(fsys, "CLAUDE.md")).To(Equal([]byte("# Rules\n")))
			Expect(fs.ReadLink(fsys, "AGENTS.md")).To(Equal("CLAUDE.md"))
			Expect(fs.ReadFile(fsys, "AGENTS.md")).To(Equal([]byte("# Rules\n")))
			Expect(fs.ReadLink(fsys, "docs/shared.md")).To(Equal("../../outside/shared.md"))
			Expect(os.ReadFile(filepath.Join(parent, "repo", "docs", "shared.md"))).To(Equal([]byte("shared\n")))
			Expect(fs.ReadLink(fsys, "dangling.md")).To(Equal("missing.md"))
		})
	})
})

var _ = Describe("probing for symbolic links", func() {
	It("returns the error when it cannot make its probe folder, rather than blaming link support", func() {
		_, err := canCreateSymlinks(filepath.Join(GinkgoT().TempDir(), "missing"))

		Expect(err).To(HaveOccurred())
	})

	It("finds links supported on this platform", func() {
		supported, err := canCreateSymlinks(GinkgoT().TempDir())

		Expect(err).NotTo(HaveOccurred())
		Expect(supported).To(BeTrue())
	})
})

var _ = Describe("checking a stage's links", func() {
	links := []declaredLink{{Path: "AGENTS.md", Target: "CLAUDE.md"}}

	It("passes a stage that holds each declared link with its target", func() {
		fsys := fstest.MapFS{"AGENTS.md": {Data: []byte("CLAUDE.md"), Mode: fs.ModeSymlink}}

		Expect(checkStagedLinks(fsys, links)).To(Succeed())
	})

	DescribeTable("fails a stage that lost a declared link, so a link case never passes without its link",
		func(fsys fstest.MapFS, reason string) {
			Expect(checkStagedLinks(fsys, links)).To(MatchError(ContainSubstring(reason)))
		},
		Entry("the link is missing", fstest.MapFS{}, `link "AGENTS.md" was not staged`),
		Entry("a plain file stands in its place", fstest.MapFS{"AGENTS.md": {Data: []byte("CLAUDE.md")}}, `link "AGENTS.md" was not staged`),
		Entry("it points somewhere else", fstest.MapFS{"AGENTS.md": {Data: []byte("other.md"), Mode: fs.ModeSymlink}}, `link "AGENTS.md" was staged pointing to "other.md", not "CLAUDE.md"`),
	)
})
