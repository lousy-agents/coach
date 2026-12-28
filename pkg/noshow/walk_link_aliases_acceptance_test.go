package noshow_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("noshow.Run's walk through a link to a directory", func() {
	When("the linked directory holds something that only leaves a check undecided at the link's path", func() {
		DescribeTable("reports it at the link's path as well, so a run is never complete while a harness could load it",
			func(tree fstest.MapFS, want noshow.Notice) {
				tree[".claude"] = link("shared")

				report := runListing(noshow.Input{FS: tree})

				Expect(report.Notices).To(ContainElement(want))
				Expect(report.Complete).To(BeFalse())
			},
			Entry("a named pipe at a rule's path", fstest.MapFS{"shared/rules/x.md": {Mode: fs.ModeNamedPipe}},
				notice(noshow.NoticeUnreadableFile, ".claude/rules/x.md", true, reason(noshow.ReasonNotRegular))),
			Entry("a name that is not UTF-8 among the rules", fstest.MapFS{"shared/rules/\xff.md": {}},
				notice(noshow.NoticeUnreadableDirectory, ".claude/rules", true, reason(noshow.ReasonNonUTF8Name))),
		)

		DescribeTable("gives a dangling link at an agent's path its finding there, once", func(at string) {
			report := runListing(noshow.Input{FS: fstest.MapFS{".claude": link("shared"), "shared/" + at: link("missing.md")}})

			Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{".claude/" + at}))
			Expect(report.Complete).To(BeTrue())
		},
			Entry("a rule's", "rules/x.md"),
			Entry("a file's beside a skill", "skills/a/forms.md"),
		)

		It("reports them below a nested .claude link too, where a subdirectory's own rules live", func() {
			tree := fstest.MapFS{"shared/rules/x.md": {Mode: fs.ModeNamedPipe}, "pkg/.claude": link("../shared")}

			report := runListing(noshow.Input{FS: tree})

			Expect(report.Notices).To(ContainElement(
				notice(noshow.NoticeUnreadableFile, "pkg/.claude/rules/x.md", true, reason(noshow.ReasonNotRegular))))
		})

		It("reports the same things only at their own path when the link's path is no agent location", func() {
			tree := fstest.MapFS{"shared/rules/x.md": {Mode: fs.ModeNamedPipe}, "shared/old.md": link("gone.md"), "docs": link("shared")}

			report := runListing(noshow.Input{FS: tree})

			expectNotices(report,
				dangling("shared/old.md", noshow.ReasonNotExist),
				notice(noshow.NoticeSpecialFile, "shared/rules/x.md", false, reason(noshow.ReasonNamedPipe)))
		})
	})

	When("files below the link lie where the walk would not go if it walked the link's path", func() {
		It("leaves out a file under a directory the spec skips by its parent's name, which only the link's name can change", func() {
			tree := fstest.MapFS{"src/fixtures/a.md": {}, "tests": link("src")}

			report := runListing(noshow.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"src/fixtures/a.md"}))
		})

		It("leaves out a file deeper than max_depth counted from the link, with one notice", func() {
			tree := fstest.MapFS{"lnk": link("x"), "x/top.md": {}, "x/b/c.md": {}, "x/b/d.md": {}}

			report := runListing(noshow.Input{FS: tree, Limits: noshow.Limits{MaxDepth: 1}})

			Expect(report.Facts.Files).To(Equal([]string{"lnk/top.md", "x/top.md"}))
			Expect(report.Notices).To(ConsistOf(limitReached("lnk/b", "max_depth", 1), limitReached("x/b", "max_depth", 1)))
		})

		It("walks a directory the walk left out at max_depth when the link shows it within max_depth", func() {
			tree := fstest.MapFS{"near": link("a/b"), "a/b/c/d.md": {}}

			report := runListing(noshow.Input{FS: tree, Limits: noshow.Limits{MaxDepth: 2}})

			Expect(report.Facts.Files).To(Equal([]string{"near/c/d.md"}))
			Expect(report.Notices).To(ConsistOf(limitReached("a/b/c", "max_depth", 2)))
		})
	})

	When("the link leads to a directory the walk did not list, such as one the spec skips", func() {
		It("walks it at the link's path", func() {
			tree := fstest.MapFS{"node_modules/pkg/a.md": {}, "vendored": link("node_modules/pkg")}

			report := runListing(noshow.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"vendored/a.md"}))
			expectNotices(report)
		})
	})
})
