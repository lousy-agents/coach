package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("doctor.Run's walk through a link to a directory", func() {
	When("the linked directory holds something that only leaves a check undecided at the link's path", func() {
		DescribeTable("reports it at the link's path as well, so a run is never complete while a harness could load it",
			func(tree fstest.MapFS, want doctor.Notice) {
				tree[".claude"] = link("shared")

				report := runListing(doctor.Input{FS: tree})

				Expect(report.Notices).To(ContainElement(want))
				Expect(report.Complete).To(BeFalse())
			},
			Entry("a named pipe at a rule's path", fstest.MapFS{"shared/rules/x.md": {Mode: fs.ModeNamedPipe}},
				notice(doctor.NoticeUnreadableFile, ".claude/rules/x.md", true, reason(doctor.ReasonNotRegular))),
			Entry("a dangling link at the path of a file beside a skill", fstest.MapFS{"shared/skills/a/forms.md": link("missing.md")},
				unresolved(".claude/skills/a/forms.md", doctor.ReasonNotExist)),
			Entry("a name that is not UTF-8 among the rules", fstest.MapFS{"shared/rules/\xff.md": {}},
				notice(doctor.NoticeUnreadableDirectory, ".claude/rules", true, reason(doctor.ReasonNonUTF8Name))),
		)

		It("gives a dangling link at a rule's path its finding there, once", func() {
			report := runListing(doctor.Input{FS: fstest.MapFS{".claude": link("shared"), "shared/rules/x.md": link("missing.md")}})

			Expect(subjectsOf(report, danglingAgentLink)).To(Equal([]string{".claude/rules/x.md"}))
			Expect(report.Complete).To(BeTrue())
		})

		It("reports them below a nested .claude link too, where a subdirectory's own rules live", func() {
			tree := fstest.MapFS{"shared/rules/x.md": {Mode: fs.ModeNamedPipe}, "pkg/.claude": link("../shared")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Notices).To(ContainElement(
				notice(doctor.NoticeUnreadableFile, "pkg/.claude/rules/x.md", true, reason(doctor.ReasonNotRegular))))
		})

		It("reports the same things only at their own path when the link's path is no agent location", func() {
			tree := fstest.MapFS{"shared/rules/x.md": {Mode: fs.ModeNamedPipe}, "shared/old.md": link("gone.md"), "docs": link("shared")}

			report := runListing(doctor.Input{FS: tree})

			expectNotices(report,
				dangling("shared/old.md", doctor.ReasonNotExist),
				notice(doctor.NoticeSpecialFile, "shared/rules/x.md", false, reason(doctor.ReasonNamedPipe)))
		})
	})

	When("files below the link lie where the walk would not go if it walked the link's path", func() {
		It("leaves out a file under a directory the spec skips by its parent's name, which only the link's name can change", func() {
			tree := fstest.MapFS{"src/fixtures/a.md": {}, "tests": link("src")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"src/fixtures/a.md"}))
		})

		It("leaves out a file deeper than max_depth counted from the link, with one notice", func() {
			tree := fstest.MapFS{"lnk": link("x"), "x/top.md": {}, "x/b/c.md": {}, "x/b/d.md": {}}

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: 1}})

			Expect(report.Facts.Files).To(Equal([]string{"lnk/top.md", "x/top.md"}))
			Expect(report.Notices).To(ConsistOf(limitReached("lnk/b", "max_depth", 1), limitReached("x/b", "max_depth", 1)))
		})

		It("walks a directory the walk left out at max_depth when the link shows it within max_depth", func() {
			tree := fstest.MapFS{"near": link("a/b"), "a/b/c/d.md": {}}

			report := runListing(doctor.Input{FS: tree, Limits: doctor.Limits{MaxDepth: 2}})

			Expect(report.Facts.Files).To(Equal([]string{"near/c/d.md"}))
			Expect(report.Notices).To(ConsistOf(limitReached("a/b/c", "max_depth", 2)))
		})
	})

	When("the link leads to a directory the walk did not list, such as one the spec skips", func() {
		It("walks it at the link's path", func() {
			tree := fstest.MapFS{"node_modules/pkg/a.md": {}, "vendored": link("node_modules/pkg")}

			report := runListing(doctor.Input{FS: tree})

			Expect(report.Facts.Files).To(Equal([]string{"vendored/a.md"}))
			expectNotices(report)
		})
	})
})
