package doctor_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	placeProblem = "The file is there, but Claude Code reads the colon right after this @import's path and what follows it, such as a line number or a function's name, " +
		"as part of the file's name, so it loads nothing."
	placeAdvice = "If the file is meant to be loaded, put a space right after the path: Claude Code loads whole files. If the text only points at a place in the file, leave out the @, or put it in a code span."
	// fromRootToo is what the advice on an @ that is no import to Claude Code adds for a path written from the root.
	fromRootToo = " To load it, write the path from this file's folder too, with one `../` for each folder between this file and the root."
)

var _ = Describe("A line number or a name after a colon right after an @path, though the file is there (Claude Code 2.1.358; #1468)", func() {
	present := fstest.MapFS{"src/app.ts": file(""), "docs/x.md": file(""), "docs/y.md": file(""), "Makefile": file(""), "main.ts": file("")}

	DescribeTable("warns, since it is usually a reference to code", func(content, subject string) {
		finding := onlyFinding(content, present)

		Expect(verdictOf(finding)).To(Equal(warnsGlued))
		Expect(finding.Subject.Text).To(Equal(subject))
		Expect(finding.Evidence.Text).To(Equal("@" + subject))
		Expect(finding.Problem).To(Equal(placeProblem))
		Expect(finding.Remediation).To(Equal(placeAdvice))
	},
		Entry("a line", "The bug is in @src/app.ts:12 today.\n", "src/app.ts:12"),
		Entry("a line and a column", "@src/app.ts:12:5\n", "src/app.ts:12:5"),
		Entry("a range", "@src/app.ts:12-20\n", "src/app.ts:12-20"),
		Entry("a line in brackets", "(see @src/app.ts:12)\n", "src/app.ts:12)"),
		Entry("a line and a comma", "See @src/app.ts:12, then go.\n", "src/app.ts:12,"),
		Entry("a line and a mark of Chinese", "见 @src/app.ts:12。\n", "src/app.ts:12。"),
		Entry("a line of a document", "@docs/x.md:12\n", "docs/x.md:12"),
		Entry("a line of code with no folder", "@main.ts:12\n", "main.ts:12"),
		Entry("a function (consensus panel round 34, Q3)", "@src/app.ts:run\n", "src/app.ts:run"),
		Entry("a call", "See @src/app.ts:run() now.\n", "src/app.ts:run()"),
		Entry("a test, as pytest writes it", "@src/app.ts::test_run\n", "src/app.ts::test_run"),
		Entry("a name that starts with a _", "@src/app.ts:_run\n", "src/app.ts:_run"),
		Entry("a word with no space before it", "@docs/x.md:see it\n", "docs/x.md:see"),
		Entry("a line in a list item", "- @src/app.ts:12\n", "src/app.ts:12"),
	)

	DescribeTable("gives a low finding after a name with no extension, which may be no file", func(content string) {
		finding := onlyFinding(content, present)

		Expect(verdictOf(finding)).To(Equal(mayBeAnother))
		Expect([]string{finding.Problem, finding.Remediation}).To(Equal([]string{placeProblem, placeAdvice}))
	},
		Entry("a line", "@Makefile:12\n"), Entry("a target", "@Makefile:build\n"),
	)

	It("places the whole of what Claude Code reads", func() {
		Expect(onlyFinding("See @src/app.ts:12 now.\n", present).Range).To(Equal(&doctor.Range{StartLine: 1, EndLine: 1, StartColumn: 5, EndColumn: 19}))
	})

	It("warns once for a file however many of its lines the text names", func() {
		Expect(onlyFinding("@src/app.ts:12 calls @src/app.ts:40\n", present).Subject.Text).To(Equal("src/app.ts:12"))
	})

	It("says how to write a path from the root in a rule, and does not block", func() {
		tree := fstest.MapFS{".claude/rules/a.md": file("See @src/app.ts:12.\n"), "src/app.ts": file("")}

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(warnsGlued))
		Expect(report.Findings[0].Remediation).To(Equal(placeAdvice + fromRootToo))
	})

	It("still warns past the fourth level", func() {
		tree := importChain("@5.md:12\n")
		tree["5.md"] = file("")

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(warnsGlued))
	})

	It("does not count toward the imports that max_edges bounds", func() {
		tree := claudeTree("@docs/x.md:1 @docs/y.md:2\n\n@./gone.md @./lost.md\n", present)

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 4}})

		Expect(report.Complete).To(BeTrue())
		Expect(subjectsOf(report, malformedImport)).To(ConsistOf("docs/x.md:1", "docs/y.md:2", "./gone.md", "./lost.md"))
	})

	It("never leaves out what blocks for them", func() {
		tree := claudeTree("@docs/x.md:1 @docs/y.md:2 @src/app.ts:3\n", present)
		tree[".claude/CLAUDE.md"] = file("@./gone.md @./lost.md @./away.md\n")

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 3}})

		Expect(report.Complete).To(BeTrue())
		Expect(report.Findings).To(HaveLen(6))
	})

	It("follows a file whose name ends in such a number", func() {
		report := runOnce(doctor.Input{FS: claudeTree("@notes:12\n", fstest.MapFS{"notes:12": file(""), "notes": file("")})})

		expectNoFindings(report)
		Expect(importedFiles(report)).To(Equal([]string{"notes:12"}))
	})

	DescribeTable("says nothing", func(content string) {
		report := runOnce(doctor.Input{FS: claudeTree(content, present)})

		expectNoFindings(report)
		Expect(report.Complete).To(BeTrue())
	},
		Entry("where no file has the path", "@src/gone.ts:12 and @docs/gone.md:3\n"),
		Entry("where Claude Code loads the file all the same", "@docs/x.md\n\nLine @docs/x.md:12 matters.\n"),
		Entry("of a path in a code span", "See `@src/app.ts:12`.\n"),
		Entry("of a path in a code span in a list item", "- See ` @src/app.ts:12 `.\n"),
		Entry("of a path right after another character", "(@src/app.ts:12)\n"),
		Entry("of a host and its port", "me@localhost:8080 and @localhost:8080\n"),
		Entry("of a colon that ends a clause after a path that loads", "@docs/x.md: read it\n"),
		Entry("of a folder", "@src:12\n"),
		Entry("of a file whose type Claude Code does not load", "@logo.png:12\n"),
	)

	It("reads a word of many colons and numbers once", func() {
		content := "@src/app.ts" + strings.Repeat(":-x", 1_000) + "\n"

		expectNoFindings(runOnce(doctor.Input{FS: claudeTree(content, present)}))
	})
})
