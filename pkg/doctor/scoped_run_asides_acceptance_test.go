package doctor_test

import (
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	openGluedFix   = "Claude Code loads nothing here because a character stands right before the `@`: put a space before it to import the file, or put the path in backticks if you only meant to name it."
	openHTMLFix    = "Claude Code loads nothing here because the path stands in an HTML block: put a blank line above and below it, at the start of a line of its own, to import the file, or put the path in backticks if you only meant to name it."
	openPlaceFix   = "Claude Code loads nothing here because it reads the `:` and what follows as part of the file's name: put a space right after the path to import the file, or put it all in backticks if you only meant to name a place in it."
	openTouchedFix = "Claude Code loads nothing here because it reads the text right after the path as part of the file's name: put a space right after the path to import the file, or put the path in backticks if you only meant to name it."
	openJoinedFix  = "Claude Code loads nothing here because it reads the paths that touch one another as one name: put each `@import` on its own line, or a space before each `@` and one after each path, to import the files, or put a path in backticks if you only meant to name it."
	openLeaveOut   = " Leave out one whose file is not there."
	openJoinedRoot = " Write a path that is one from the repository's root from this file's folder, with one `../` for each folder between this file and the root. Leave out one only when neither folder has its file."
	openRootAdvice = " To load it, write the path from this file's folder too, with one `../` for each folder between this file and the root."
)

var _ = Describe("A scoped run of a file with text that names a file and loads nothing for it (#1487, #1468)", func() {
	loader := file("@../docs/x.md\n")

	DescribeTable("gives no finding when no file it read loads that one, and says in a notice where the text is, what to do and that only a full run decides it (council rounds 35, Q1, and 37, Q1)",
		func(text string, line, column int, fix string) {
			for _, tree := range []fstest.MapFS{
				{"CLAUDE.md": file(text), "docs/x.md": file(""), "docs/y.md": file("")},
				{"CLAUDE.md": file(text), "docs/x.md": file(""), "docs/y.md": file(""), "p/CLAUDE.md": loader},
			} {
				report := scopedTo(tree, "CLAUDE.md")

				Expect(report.Findings).To(BeEmpty())
				Expect(report.Complete).To(BeTrue())
				Expect(report.Scope.FullScanAdvised).To(BeTrue())
				Expect(report.Facts.Edges).To(BeEmpty())
				want := undecided("CLAUDE.md", "load_status", malformedImport)
				want.Detail.Line, want.Detail.Column, want.Detail.Fix = line, column, fix
				expectNotices(report, want)
			}
		},
		Entry("an @ right after a bracket", "Read (@docs/x.md) first\n", 1, 7, openGluedFix),
		Entry("the first of two such", "a\n(@docs/x.md)\n(@docs/y.md)\n", 2, 2, openGluedFix),
		Entry("an @ in an HTML block", "<rules>\n@docs/x.md\n</rules>\n", 2, 1, openHTMLFix),
		Entry("a line number after the path", "see @docs/x.md:12\n", 1, 5, openPlaceFix),
		Entry("text right after the path", "see @docs/x.md's\n", 1, 5, openTouchedFix),
		Entry("a file and another right after it", "@docs/x.md,@docs/y.md\n", 1, 1, openJoinedFix+openLeaveOut),
		Entry("two files with a footnote's mark between them", "@docs/x.md[^1],@docs/y.md\n", 1, 1, openJoinedFix+openLeaveOut),
	)

	DescribeTable("gives a notice for each kind of text that it leaves open", func(text string, fixes ...string) {
		report := scopedTo(fstest.MapFS{"CLAUDE.md": file(text), "docs/x.md": file("")}, "CLAUDE.md")

		Expect(report.Findings).To(BeEmpty())
		given := []string{}
		for _, notice := range report.Notices {
			given = append(given, notice.Detail.Fix)
		}
		Expect(given).To(ConsistOf(fixes))
	},
		Entry("two", "(@docs/x.md) and @docs/x.md:12\n", openGluedFix, openPlaceFix),
		Entry("all", "(@docs/x.md), @docs/x.md:12 and @docs/x.md's\n<div>\n@docs/x.md\n</div>\n", openGluedFix, openPlaceFix, openTouchedFix, openHTMLFix),
	)

	DescribeTable("names each rule that a full run may find one of several paths by, which touch one another", func(path string, rules ...string) {
		tree := fstest.MapFS{path: file("@docs/x.md,@./docs\n"), "docs/x.md": file("")}

		Expect(openAt(scopedTo(tree, path))[path]).To(ConsistOf(rules))
	},
		Entry("in a file that Claude Code loads", "CLAUDE.md", malformedImport, "doctor/unread-claude-import"),
		Entry("in one that another file may import", "x.md", malformedImport, "doctor/unread-claude-import", "doctor/too-deep-claude-import"),
	)

	DescribeTable("says how to write a path that names the file only from the root", func(text, fix string) {
		report := scopedTo(fstest.MapFS{"p/CLAUDE.md": file(text), "docs/x.md": file("")}, "p/CLAUDE.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Notices).To(HaveLen(1))
		Expect(report.Notices[0].Detail.Fix).To(Equal(fix + openRootAdvice))
	},
		Entry("after a bracket", "(@docs/x.md)\n", openGluedFix),
		Entry("in HTML", "<b-c>\n@docs/x.md\n</b-c>\n", openHTMLFix),
		Entry("with a line number", "@docs/x.md:12\n", openPlaceFix),
		Entry("with text right after it", "@docs/x.md's\n", openTouchedFix),
	)

	DescribeTable("says how to write two paths of which one at least names its file only from the root (review of PR 1504, M13)", func(text string) {
		report := scopedTo(fstest.MapFS{"p/CLAUDE.md": file(text), "p/README.md": file(""), "docs/x.md": file(""), "docs/y.md": file("")}, "p/CLAUDE.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Notices).To(HaveLen(1))
		Expect(report.Notices[0].Detail.Fix).To(Equal(openJoinedFix + openJoinedRoot))
	},
		Entry("both", "@docs/x.md+@docs/y.md\n"), Entry("the second", "@README.md,@docs/x.md\n"), Entry("the first", "@docs/x.md,@README.md\n"),
	)

	It("gives the same advice at the one of two that the run does not see loaded", func() {
		tree := fstest.MapFS{"CLAUDE.md": file("@docs/x.md\n\n@docs/x.md+@docs/y.md\n"), "docs/x.md": file(""), "docs/y.md": file("")}

		want := undecided("CLAUDE.md", "load_status", malformedImport)
		want.Detail.Line, want.Detail.Column, want.Detail.Fix = 3, 12, openJoinedFix+openLeaveOut

		expectNotices(scopedTo(tree, "CLAUDE.md"), want)
	})

	DescribeTable("says nothing when the run itself sees the file loaded, as a full run", func(text string) {
		tree := fstest.MapFS{"CLAUDE.md": file("@docs/x.md\n\n" + text), "docs/x.md": file("")}

		report := scopedTo(tree, "CLAUDE.md")

		Expect(report.Findings).To(BeEmpty())
		Expect(report.Notices).To(BeEmpty())
		Expect(runOnce(doctor.Input{FS: tree}).Findings).To(BeEmpty())
	},
		Entry("after a bracket", "and (@docs/x.md)\n"),
		Entry("in HTML", "<rules>\n@docs/x.md\n</rules>\n"),
		Entry("with a line number", "see @docs/x.md:12\n"),
	)

	DescribeTable("warns as a full run when the run itself sees all the files loaded that the text around a path keeps from loading", func(text string) {
		tree := fstest.MapFS{"CLAUDE.md": file("@docs/x.md\n@docs/y.md\n\n" + text), "docs/x.md": file(""), "docs/y.md": file("")}

		report := scopedTo(tree, "CLAUDE.md")

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Blocking).To(BeFalse())
		Expect(report.Findings).To(Equal(runOnce(doctor.Input{FS: tree}).Findings))
		Expect(report.Notices).To(BeEmpty())
	},
		Entry("one", "see @docs/x.md's\n"),
		Entry("two", "see @docs/x.md,@docs/y.md\n"),
	)

	DescribeTable("blocks as a full run where no other file can change it", func(tree fstest.MapFS, path string) {
		report := scopedTo(tree, path)

		Expect(report.Findings).To(HaveLen(1))
		Expect(report.Findings[0].Blocking).To(BeTrue())
		Expect(report.Findings).To(Equal(runOnce(doctor.Input{FS: tree}).Findings))
		Expect(report.Notices).To(BeEmpty())
	},
		Entry("at a path from the root with nothing around it", fstest.MapFS{"p/CLAUDE.md": file("@docs/x.md\n"), "docs/x.md": file("")}, "p/CLAUDE.md"),
		Entry("at two missing ones of three, when the run sees the other loaded", fstest.MapFS{"CLAUDE.md": file("@docs/x.md\n@docs/x.md,@docs/a.md,@docs/b.md\n"), "docs/x.md": file("")}, "CLAUDE.md"),
		Entry("at the missing one of two, when the run sees the other loaded", fstest.MapFS{"CLAUDE.md": file("@docs/x.md\n@docs/x.md,@docs/b.md\n"), "docs/x.md": file("")}, "CLAUDE.md"),
	)

	DescribeTable("gives the notice for an AGENTS.md that was named too, when a CLAUDE.md of its folder keeps it out", func(text string) {
		tree := fstest.MapFS{"CLAUDE.md": file("x\n"), "AGENTS.md": file("x\n"), "docs/y.md": file(""), "p/CLAUDE.md": file(text)}

		Expect(openAt(scopedTo(tree, "AGENTS.md", "p/CLAUDE.md"))).To(HaveKeyWithValue("p/CLAUDE.md", []string{malformedImport}))
	},
		Entry("after a bracket", "(@../AGENTS.md)\n"),
		Entry("in HTML", "<b-c>\n@../AGENTS.md\n</b-c>\n"),
		Entry("with a line number", "@../AGENTS.md:12\n"),
		Entry("with text right after it", "@../AGENTS.md's\n"),
		Entry("with another path right after it", "@../docs/y.md,@../AGENTS.md\n"),
	)

	DescribeTable("is complete, as a full run, when claudeMdExcludes may keep a file out in some folder and a notice says already that only a full run decides the text",
		func(pattern string, tree fstest.MapFS, path string) {
			tree[".claude/settings.json"] = file(`{"claudeMdExcludes": ["` + pattern + `"]}`)

			report := scopedTo(tree, path)

			Expect(runOnce(doctor.Input{FS: tree}).Complete).To(BeTrue())
			Expect(report.Complete).To(BeTrue())
			Expect(openAt(report)).To(HaveKey(path))
		},
		Entry("the file that is named", "**/rules/**/c.md", fstest.MapFS{"dist/c.md": file(""), "p/CLAUDE.md": file("@dist/c.md's\n")}, "p/CLAUDE.md"),
		Entry("both files", "**/p/**", fstest.MapFS{"docs/CLAUDE.md": file(""), "CLAUDE.local.md": file("@docs/CLAUDE.md's\n")}, "CLAUDE.local.md"),
	)
})
