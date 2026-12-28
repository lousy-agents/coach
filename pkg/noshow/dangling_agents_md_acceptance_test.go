package noshow_test

import (
	"io/fs"
	"slices"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A link to nothing at an AGENTS.md that is written in other letters (consensus panel round 40, Q5)", func() {
	at := func(tree fs.FS, path string) noshow.Finding {
		GinkgoHelper()
		found := slices.DeleteFunc(linkFindings(runOnce(noshow.Input{FS: tree})), func(found noshow.Finding) bool { return found.Path != path })
		Expect(found).To(HaveLen(1))
		return found[0]
	}

	DescribeTable("blocks in the root, where Copilot CLI reads it when no AGENTS.md is there (Copilot CLI 1.0.129)", func(path string, beside fstest.MapFS) {
		tree := fstest.MapFS{path: link("gone")}
		for name, file := range beside {
			tree[name] = file
		}

		found := at(tree, path)

		Expect(verdictOf(found)).To(Equal(blocksLink))
		Expect(found.Problem).To(Equal(linkLoses("GitHub Copilot CLI", "instructions") + " It reads this file when the root has no AGENTS.md."))
		Expect(found.Remediation).To(Equal(danglingAdvice))
	},
		Entry("an agents.md", "agents.md", nil),
		Entry("an AGENTS.MD", "AGENTS.MD", nil),
		Entry("beside the files of other agents", "agents.md", fstest.MapFS{"CLAUDE.md": file("Text.\n"), "GEMINI.md": file("Text.\n")}),
		Entry("beside an AGENTS.md in a folder", "agents.md", fstest.MapFS{"pkg/AGENTS.md": file("Text.\n")}),
		Entry("beside an AGENTS.md that leads to nothing too", "agents.md", fstest.MapFS{"AGENTS.md": link("gone")}),
		Entry("beside a folder of that name", "agents.md", fstest.MapFS{"AGENTS.md/x.md": file("")}),
	)

	DescribeTable("only warns where Copilot CLI goes by another file, so that it loses nothing", func(path string, beside fstest.MapFS) {
		tree := fstest.MapFS{path: link("gone")}
		for name, file := range beside {
			tree[name] = file
		}

		found := at(tree, path)

		Expect(verdictOf(found)).To(Equal(warnsNeeded))
		Expect(found.Problem).To(Equal(linkLoses(readsAgentsMD, "instructions") + " " + ignoresCase))
	},
		Entry("an agents.md beside the AGENTS.md", "agents.md", fstest.MapFS{"AGENTS.md": file("Text.\n")}),
		Entry("an AGENTS.MD beside the AGENTS.md", "AGENTS.MD", fstest.MapFS{"AGENTS.md": file("Text.\n")}),
		Entry("an agents.md beside an AGENTS.MD", "agents.md", fstest.MapFS{"AGENTS.MD": file("Text.\n")}),
		Entry("an AGENTS.MD beside an agents.md", "AGENTS.MD", fstest.MapFS{"agents.md": file("Text.\n")}),
		Entry("an agents.md beside an Agents.md", "agents.md", fstest.MapFS{"Agents.md": file("Text.\n")}),
		Entry("an AGENTS.md that is empty", "agents.md", fstest.MapFS{"AGENTS.md": file("")}),
		Entry("an AGENTS.md that is a link to a file", "agents.md", fstest.MapFS{"AGENTS.md": link("docs/x.md"), "docs/x.md": file("Text.\n")}),
		Entry("an AGENTS.md that git ignores", "agents.md", fstest.MapFS{"AGENTS.md": file("Text.\n"), ".gitignore": file("AGENTS.md\n")}),
		Entry("an AGENTS.md that leads out of the repository", "agents.md", fstest.MapFS{"AGENTS.md": link("../x.md")}),
	)

	It("does not block when it cannot tell whether an AGENTS.md is there", func() {
		tree := fstest.MapFS{"agents.md": link("gone"), "AGENTS.md": file("Text.\n")}

		found := at(failingPathsFS{tree: tree, failing: map[string]error{"lstat:AGENTS.md": fs.ErrPermission}}, "agents.md")

		Expect(verdictOf(found)).To(Equal(warnsNeeded))
	})

	It("does not block for its author where git ignores what the link leads to", func() {
		found := at(fstest.MapFS{"agents.md": link("mine.md"), ".gitignore": file("mine.md\n")}, "agents.md")

		Expect(verdictOf(found)).To(Equal(warnsLink))
		Expect(found.Problem).To(HaveSuffix(danglingToIgnored))
	})
})
