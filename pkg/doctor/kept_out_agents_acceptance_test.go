package doctor_test

import (
	"io/fs"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What Claude Code reads before it decides about an AGENTS.md (Claude Code 2.1.358; #1427)", func() {
	keptOut := func(more fstest.MapFS) fstest.MapFS {
		tree := fstest.MapFS{
			"pk/CLAUDE.md": file("Text.\n"), "pk/AGENTS.md": file("@../docs/x.md\n"), "pk/sub/AGENTS.md": file("See\n@../../docs/x.md\n"), "docs/x.md": file("@./gone.md\n"),
		}
		for name, each := range more {
			tree[name] = each
		}
		return tree
	}

	It("does not check a file that an AGENTS.md left out for a CLAUDE.md marked as read, and says that the import of it below loads nothing", func() {
		report := runOnce(doctor.Input{FS: keptOut(nil)})

		Expect(subjectsOf(report, malformedImport)).To(BeEmpty())
		Expect(edgeStatuses(report)).To(Equal([][2]string{{"../../docs/x.md", string(doctor.EdgeAlreadyRead)}}))
		Expect(report.Facts.Edges[0].To).To(Equal("docs/x.md"))
		found := findingsOf(report, shadowedImport)
		Expect(found).To(HaveLen(1))
		Expect([]any{found[0].Path, found[0].Range.StartLine, found[0].Severity, found[0].Blocking}).To(Equal([]any{"pk/sub/AGENTS.md", 2, doctor.SeverityHigh, true}))
		Expect([]any{found[0].Confidence, found[0].Basis}).To(Equal([]any{doctor.ConfidenceHigh, doctor.BasisDeterministic}))
		Expect(findingsOf(report, unreadImport)).To(BeEmpty())
		Expect(report.Complete).To(BeTrue())
	})

	DescribeTable("checks the file where Claude Code loads it all the same",
		func(more fstest.MapFS) {
			report := runOnce(doctor.Input{FS: keptOut(more)})

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"./gone.md"}))
			Expect(findingsOf(report, shadowedImport)).To(BeEmpty())
			Expect(report.Complete).To(BeTrue())
		},
		Entry("another folder's AGENTS.md imports it", fstest.MapFS{"q/AGENTS.md": file("@../docs/x.md\n")}),
		Entry("the CLAUDE.md imports it", fstest.MapFS{"pk/CLAUDE.md": file("@../docs/x.md\n")}),
		Entry("nothing stands in for the AGENTS.md above", fstest.MapFS{"pk/CLAUDE.md": file("")}),
		Entry("the AGENTS.md above does not import it", fstest.MapFS{"pk/AGENTS.md": file("Text.\n")}),
	)

	It("does not count what the AGENTS.md that is left out imports against max_edges before the rest", func() {
		report := runOnce(doctor.Input{FS: keptOut(fstest.MapFS{"docs/x.md": file("Text.\n")}), Limits: doctor.Limits{MaxEdges: 1}})

		Expect(report.Notices).To(Equal([]doctor.Notice{limitReached("pk/AGENTS.md", "max_edges", 1)}))
		Expect(edgeStatuses(report)).To(Equal([][2]string{{"../../docs/x.md", string(doctor.EdgeOK)}}))
	})

	It("does not go through an AGENTS.md that is left out where Claude Code loads no other below", func() {
		tree := keptOut(fstest.MapFS{"pk/AGENTS.md": file("@../docs/x.md\n@../docs/y.md\n"), "docs/y.md": file("Text.\n")})
		delete(tree, "pk/sub/AGENTS.md")
		fsys := newImportRecordingFS(tree)

		report := runOnce(doctor.Input{FS: fsys, Limits: doctor.Limits{MaxEdges: 1}})

		Expect(report.Notices).To(BeEmpty())
		Expect(fsys.calls("open:docs/x.md")).To(BeZero())
	})

	It("records no import of the AGENTS.md that is left out, where max_edges stops the checks inside it either", func() {
		tree := keptOut(fstest.MapFS{"pk/AGENTS.md": file("@../docs/x.md\n@../docs/y.md\n"), "docs/x.md": file("Text.\n"), "docs/y.md": file("Text.\n")})

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 2}})

		Expect(report.Notices).To(Equal([]doctor.Notice{limitReached("pk/AGENTS.md", "max_edges", 2)}))
		Expect(edgeStatuses(report)).To(Equal([][2]string{{"../../docs/x.md", string(doctor.EdgeOK)}}))
	})

	DescribeTable("says so when it cannot read what the AGENTS.md that is left out goes through, which may be what decides",
		func(fsys func(tree fstest.MapFS) fs.FS, want ...doctor.Notice) {
			report := runOnce(doctor.Input{FS: fsys(keptOut(fstest.MapFS{"pk/AGENTS.md": file("@../docs/y.md\n"), "docs/x.md": file("Text.\n"), "docs/y.md": file("@x.md\n")}))})

			Expect(report.Notices).To(Equal(want))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("a file that cannot be opened", func(tree fstest.MapFS) fs.FS {
			return failingPathsFS{tree: tree, failing: map[string]error{"open:docs/y.md": fs.ErrPermission}}
		}, notice(doctor.NoticeUnreadableFile, "docs/y.md", true, reason(doctor.ReasonPermission))),
		Entry("a path that cannot be looked at", func(tree fstest.MapFS) fs.FS {
			delete(tree, "docs/y.md")
			tree["docs/y.md"] = link("../node_modules/y.md")
			tree["node_modules/y.md"] = file("@../docs/x.md\n")
			return failingPathsFS{tree: tree, failing: map[string]error{"lstat:node_modules/y.md": fs.ErrPermission}}
		}, unresolved("docs/y.md", doctor.ReasonPermission), notice(doctor.NoticeUnreadableDirectory, "node_modules/y.md", true, reason(doctor.ReasonPermission))),
	)

	It("counts a file by the shortest way to it where that of the AGENTS.md is found last and max_edges stops the checks", func() {
		tree := chainFrom(map[string]string{"a/CLAUDE.md": "@b/CLAUDE.md\n@../a1.md\n", "a/b/CLAUDE.md": "Text.\n", "a/b/AGENTS.md": "@../../a4.md\n@./gone.md\n"})

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 7}})

		Expect(report.Notices).To(Equal([]doctor.Notice{limitReached("a/b/AGENTS.md", "max_edges", 7)}))
		Expect(edgeStatuses(report)).To(ContainElement([2]string{"a5.md", string(doctor.EdgeOK)}))
	})

	It("lists no path of an ignored AGENTS.md that is left out beside the file it is a link to", func() {
		report := runOnce(doctor.Input{FS: ignoring("pk/.claude/AGENTS.md\n", keptOut(fstest.MapFS{"pk/CLAUDE.md": file("[x](gone.md)\n"), "pk/.claude/AGENTS.md": link("../CLAUDE.md")}))})

		found := findingsOf(report, "doctor/broken-reference")
		Expect(found).To(HaveLen(1))
		Expect(found[0].RelatedLocations).To(BeEmpty())
	})

	DescribeTable("loads a folder's AGENTS.md once its CLAUDE.md was read for a memory file above, which leaves nothing to stand in for it",
		func(tree fstest.MapFS, loads bool) {
			tree["a/b/AGENTS.md"] = file("@./gone.md\n")

			report := runOnce(doctor.Input{FS: tree})

			Expect(subjectsOf(report, malformedImport)).To(HaveLen(map[bool]int{true: 1}[loads]))
			Expect(report.Complete).To(BeTrue())
		},
		Entry("CLAUDE.md above imports it", fstest.MapFS{"a/CLAUDE.md": file("@b/CLAUDE.md\n"), "a/b/CLAUDE.md": file("Text.\n")}, true),
		Entry("CLAUDE.local.md above imports it", fstest.MapFS{"a/CLAUDE.local.md": file("@b/CLAUDE.md\n"), "a/b/CLAUDE.md": file("Text.\n")}, true),
		Entry("a rule above imports it", fstest.MapFS{"a/.claude/rules/r.md": file("@../../b/CLAUDE.md\n"), "a/b/CLAUDE.md": file("Text.\n")}, false),
		Entry("it is a link to the CLAUDE.md above", fstest.MapFS{"a/CLAUDE.md": file("Text.\n"), "a/b/CLAUDE.md": link("../CLAUDE.md")}, true),
		Entry("a CLAUDE.local.md beside it was not read", fstest.MapFS{"a/CLAUDE.md": file("@b/CLAUDE.md\n"), "a/b/CLAUDE.md": file("Text.\n"), "a/b/CLAUDE.local.md": file("Text.\n")}, false),
		Entry("in an AGENTS.md that git ignores", ignoring("AGENTS.md\n", fstest.MapFS{"a/CLAUDE.md": file("@b/CLAUDE.md\n"), "a/b/CLAUDE.md": file("Text.\n")}), true),
		Entry("in a .claude/AGENTS.md that git ignores", ignoring(".claude/\n", fstest.MapFS{"a/CLAUDE.md": file("@b/CLAUDE.md\n"), "a/b/CLAUDE.md": file("Text.\n"), "a/b/.claude/AGENTS.md": file("Text.\n")}), true),
	)

	It("opens each file once where it learns so late that an AGENTS.md is loaded", func() {
		fsys := newImportRecordingFS(ignoring("a/b/.claude/AGENTS.md\n", fstest.MapFS{
			"a/CLAUDE.md": file("@b/CLAUDE.md\n"), "a/b/CLAUDE.md": file("Text.\n"), "a/b/.claude/AGENTS.md": file("[x](gone.md)\n@./gone.md\n"),
		}))

		report := runOnce(doctor.Input{FS: fsys})

		Expect(fsys.calls("open:a/b/.claude/AGENTS.md")).To(Equal(1))
		Expect(subjectsOf(report, "doctor/broken-reference")).To(Equal([]string{"gone.md"}))
		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"./gone.md"}))
	})

	It("says what the import that loads nothing needs", func() {
		found := findingsOf(runOnce(doctor.Input{FS: keptOut(nil)}), shadowedImport)

		Expect(found).To(HaveLen(1))
		Expect(found[0].Problem).To(HavePrefix("This @import names a file that Claude Code never loads, although it is there"))
		Expect(found[0].Problem).To(ContainSubstring("Claude Code 2.1.358"))
		Expect(found[0].Remediation).To(ContainSubstring("CLAUDE.md"))
	})

	It("is as sure of an import whose name has no extension, since the file is there", func() {
		found := findingsOf(runOnce(doctor.Input{FS: keptOut(fstest.MapFS{"docs/x.md": file("Text.\n"), "pk/AGENTS.md": file("@sub/notes\n"), "pk/sub/AGENTS.md": file("See @notes\n"), "pk/sub/notes": file("Text.\n")})}), shadowedImport)

		Expect(found).To(HaveLen(1))
		Expect([]any{found[0].Blocking, found[0].Confidence, found[0].Basis}).To(Equal([]any{true, doctor.ConfidenceHigh, doctor.BasisDeterministic}))
		Expect(found[0].Remediation).NotTo(ContainSubstring("cannot tell"))
	})

	It("says nothing of such a path in a code span of a list item, which nobody meant as an import", func() {
		report := runOnce(doctor.Input{FS: keptOut(fstest.MapFS{"docs/x.md": file("Text.\n"), "pk/sub/AGENTS.md": file("- run ` @../../docs/x.md `\n")})})

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Facts.Edges).To(BeEmpty())
	})
})
