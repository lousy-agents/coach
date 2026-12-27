package doctor_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	inHTMLProblem = "This @path stands in an HTML block, which starts at a line with a tag, such as <rules> or </rules>, and goes on to the next blank line. " +
		"The path is that of a file in the repository, but Claude Code reads no @import in such a block, so it loads nothing for it."
	inHTMLAdvice = "If the file is meant to be loaded, put the @import on a line of its own, at the start of the line or indented as little as the first tag of the block, since four spaces make it code, and put a blank line above it, such as after the opening tag, and one below it, such as before the closing tag. " +
		"If it is only named, leave out the @, or put the path in a code span."
)

var _ = Describe("An @path in an HTML block, where Claude Code reads no import, though the file is there (Claude Code 2.1.358; #1468)", func() {
	present := fstest.MapFS{"docs/x.md": file(""), "docs/y.md": file(""), "src/app.ts": file(""), "Makefile": file(""), "docs/my notes.md": file("")}

	DescribeTable("warns, and names the file alone", func(content string, line, column int) {
		finding := onlyFinding(content, present)

		Expect(verdictOf(finding)).To(Equal(warnsGlued))
		Expect([]string{finding.Subject.Text, finding.Evidence.Text}).To(Equal([]string{"docs/x.md", "@docs/x.md"}))
		Expect(finding.Range).To(Equal(&doctor.Range{StartLine: line, EndLine: line, StartColumn: column, EndColumn: column + len("@docs/x.md")}))
		Expect(finding.Problem).To(Equal(inHTMLProblem))
		Expect(finding.Remediation).To(Equal(inHTMLAdvice))
	},
		Entry("between two tags", "<rules>\n@docs/x.md\n</rules>\n", 2, 1),
		Entry("in a sentence", "<rules>\nBe brief. See @docs/x.md first.\n</rules>\n", 2, 15),
		Entry("in a list", "<rules>\n- @docs/x.md\n- Be brief.\n</rules>\n", 2, 3),
		Entry("right below a closing tag", "<rules>\nBe brief.\n</rules>\n@docs/x.md\n", 4, 1),
		Entry("in tags inside tags", "<project>\n<rules>\n@docs/x.md\n</rules>\n</project>\n", 3, 1),
		Entry("indented as code would be", "<rules>\n    @docs/x.md\n</rules>\n", 2, 5),
		Entry("in a tag of HTML", "<details>\n<summary>Style</summary>\n@docs/x.md\n</details>\n", 3, 1),
		Entry("on the line of the tag", "<div>@docs/x.md</div>\n", 1, 6),
		Entry("right below a line break", "Style:\n\n<br>\n@docs/x.md\n", 4, 1),
		Entry("in a block quote", "> <rules>\n> @docs/x.md\n> </rules>\n", 2, 3),
		Entry("in a list item", "- Rules:\n  <rules>\n  @docs/x.md\n  </rules>\n", 3, 3),
		Entry("in bold text", "<rules>\n**@docs/x.md**\n</rules>\n", 2, 3),
		Entry("in quotes", "<rules>\nSee \"@docs/x.md\".\n</rules>\n", 2, 6),
		Entry("with a mark of Chinese after it", "<rules>\n详见 @docs/x.md。\n</rules>\n", 2, 8),
		Entry("with a sentence's mark after it", "<rules>\nSee @docs/x.md, then go.\n</rules>\n", 2, 5),
		Entry("with 's after it", "<rules>\nFollow @docs/x.md's rules.\n</rules>\n", 2, 8),
		Entry("with a #section", "<rules>\n@docs/x.md#setup\n</rules>\n", 2, 1),
		Entry("after a comment in the block", "<rules>\n<!-- note --> @docs/x.md\n</rules>\n", 2, 15),
		Entry("below code in the block", "<rules>\n```\nmake\n```\n@docs/x.md\n</rules>\n", 5, 1),
		Entry("below text of <pre> in the block", "<div>\n<pre>\nmake\n</pre>\n@docs/x.md\n</div>\n", 5, 1),
		Entry("where lines end in CR LF", "<rules>\r\n@docs/x.md\r\n</rules>\r\n", 2, 1),
		Entry("in a block that nothing ends", "<rules>\n@docs/x.md", 2, 1),
		Entry("in the first cell of a table's row", "<rules>\n@docs/x.md|docs/z.md\n</rules>\n", 2, 1),
		Entry("in a tag whose name only starts like <pre>", "<div>\n<preferences>\n@docs/x.md\n</preferences>\n</div>\n", 3, 1),
		Entry("right after <pre> in letters of both cases", "<div>\n<PRE></pre>@docs/x.md\n", 2, 12),
		Entry("after a second <pre> on the line where the first ends", "<div>\n<pre>\ntext\n<pre>::x</pre>@docs/x.md\n", 4, 15),
		Entry("below a fence that a comment ends before", "<div><!-- a\nb --> ```\n@docs/x.md\n", 3, 1),
		Entry("in tags indented as code would be", "<project>\n    <rules>\n        @docs/x.md\n    </rules>\n</project>\n", 3, 9),
	)

	DescribeTable("warns for a name that is an import once a blank line sets it apart", func(content, subject string) {
		Expect(onlyFinding(content, present).Subject.Text).To(Equal(subject))
	},
		Entry("with no extension", "<rules>\n@Makefile\n</rules>\n", "Makefile"),
		Entry("with no extension and a comma", "<rules>\nSee @Makefile, then go.\n</rules>\n", "Makefile"),
		Entry("with a space", "<rules>\n@docs/my\\ notes.md\n</rules>\n", "docs/my notes.md"),
	)

	It("gives advice that works where the tags are indented", func() {
		fixed := "<project>\n    <rules>\n\n@docs/x.md\n\n    </rules>\n</project>\n"

		Expect(importedFiles(runOnce(doctor.Input{FS: claudeTree(fixed, present)}))).To(Equal([]string{"docs/x.md"}))
	})

	It("names the nearest file where both the folder and the root have one", func() {
		tree := fstest.MapFS{"docs/CLAUDE.md": file("\"@docs/y.md\"\n"), "docs/docs/y.md": file(""), "docs/y.md": file("")}

		Expect(runOnce(doctor.Input{FS: tree}).Facts.Edges[0].To).To(Equal("docs/docs/y.md"))
	})

	It("records what the @ names, and does not read it", func() {
		report := runOnce(doctor.Input{FS: claudeTree("<rules>\n@docs/x.md\n</rules>\n", fstest.MapFS{"docs/x.md": file("@gone.md\n")})})

		Expect(edgeStatuses(report)).To(Equal([][2]string{{"docs/x.md", "in-html"}}))
		Expect(report.Facts.Edges[0].To).To(Equal("docs/x.md"))
		Expect(report.Complete).To(BeTrue())
	})

	It("says how to write a path from the root in a rule", func() {
		tree := fstest.MapFS{".claude/rules/a.md": file("<rules>\n@docs/x.md\n</rules>\n"), "docs/x.md": file("")}

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(warnsGlued))
		Expect(report.Findings[0].Remediation).To(Equal(inHTMLAdvice + fromRootToo))
	})

	It("still warns past the fourth level, where Claude Code reads no import either", func() {
		tree := importChain("<rules>\n@5.md\n</rules>\n")
		tree["5.md"] = file("")

		report := runOnce(doctor.Input{FS: tree})

		Expect(report.Findings).To(HaveLen(1))
		Expect(verdictOf(report.Findings[0])).To(Equal(warnsGlued))
	})

	It("warns once for a file that several such blocks name", func() {
		Expect(onlyFinding(strings.Repeat("<rules>\n@docs/x.md\n</rules>\n\n", 3), present).Range.StartLine).To(Equal(2))
	})

	DescribeTable("says nothing", func(content string, imported ...string) {
		report := runOnce(doctor.Input{FS: claudeTree(content, present)})

		expectNoFindings(report)
		Expect(report.Complete).To(BeTrue())
		Expect(importedFiles(report)).To(ConsistOf(imported))
	},
		Entry("with blank lines around it, which make it an import", "<rules>\n\n@docs/x.md\n\n</rules>\n", "docs/x.md"),
		Entry("where the tag starts no block", "Rules:\n<rules>\n@docs/x.md\n</rules>\n", "docs/x.md"),
		Entry("where Claude Code loads the file all the same", "@docs/x.md\n\n<rules>\nFollow @docs/x.md.\n</rules>\n", "docs/x.md"),
		Entry("in a comment on a line", "<rules>\n<!-- @docs/x.md -->\n</rules>\n"),
		Entry("in a comment of several lines", "<rules>\n<!--\n@docs/x.md\n-->\n</rules>\n"),
		Entry("in a comment that ends below a blank line", "<rules>\n<!-- old:\n@docs/x.md\n\nmore -->\n"),
		Entry("in a comment after text", "<rules>\nBe brief. <!-- See\n@docs/x.md -->\n</rules>\n"),
		Entry("in a comment that is not in an HTML block", "<!--\n<rules>\n@docs/x.md\n</rules>\n-->\n"),
		Entry("in a code span", "<rules>\nSee `@docs/x.md` first.\n</rules>\n"),
		Entry("in a fenced code block", "<rules>\n~~~\n@docs/x.md\n~~~\n</rules>\n"),
		Entry("in a fenced code block with a shorter fence in it", "<rules>\n````\n```\n@docs/x.md\n````\n</rules>\n"),
		Entry("in a fenced code block below a line that only starts as its end does", "<rules>\n```\n``` x\n@docs/x.md\n```\n</rules>\n"),
		Entry("in a fenced code block with a fence of the other kind in it", "<rules>\n```\n~~~\n@docs/x.md\n```\n</rules>\n"),
		Entry("in a fenced code block that ends below a blank line", "<rules>\n```\n@docs/x.md\n\n```\n</rules>\n"),
		Entry("in an element for code", "<div><code>@docs/x.md</code></div>\n"),
		Entry("in <pre> alone", "<pre>\n@docs/x.md\n</pre>\n"),
		Entry("in <pre> in another tag", "<div>\n<PRE>\n@docs/x.md\n</PRE>\n</div>\n"),
		Entry("in <code> in capitals", "<div><CODE>@docs/x.md</CODE></div>\n"),
		Entry("in <pre> that nothing ends", "<div>\n<pre>\n@docs/x.md\n</div>\n"),
		Entry("in <pre> with another end tag in it", "<div>\n<pre>\n</b>@docs/x.md\n</div>\n"),
		Entry("in <pre> with the end of a tag whose name only starts like it", "<div>\n<pre>\n</preferences>\n@docs/x.md\n"),
		Entry("in the text of an image by a label", "<rules>\n![@docs/x.md][a]\n</rules>\n\n[a]: b\n"),
		Entry("of a folder's name", "<div>@Makefile/\n"),
		Entry("in a script", "<div>\n<script>\n@docs/x.md\n</script>\n</div>\n"),
		Entry("in a tag's attribute", "<div title=\"see @docs/x.md now\">\n</div>\n"),
		Entry("in a link's title", "<rules>\n[x](docs/x.md \"see @docs/x.md now\")\n</rules>\n"),
		Entry("in a processing instruction that nothing ends", "<?php @docs/x.md\necho 1\n"),
		Entry("in a processing instruction", "<?php\n@docs/x.md\n?>\n"),
		Entry("of a file that is not there", "<rules>\n@docs/gone.md and @package.json\n</rules>\n"),
		Entry("of what is no file", "<rules>\nAsk @docs, @maria or @types/node; mail me@docs/x.md.\n</rules>\n"),
		Entry("of a line of code", "<rules>\nSee @src/app.ts:12.\n</rules>\n"),
		Entry("in frontmatter", "---\na: |\n  <rules>\n  @docs/x.md\n---\nText.\n"),
	)

	It("warns of each place, where the text names the file in brackets too, since each needs another change", func() {
		report := runOnce(doctor.Input{FS: claudeTree("See (@docs/x.md).\n\n<rules>\n@docs/x.md\n</rules>\n", present)})

		Expect(edgeStatuses(report)).To(Equal([][2]string{{"docs/x.md", "glued"}, {"docs/x.md", "in-html"}}))
		Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"docs/x.md", "docs/x.md"}))
	})

	It("says nothing of a file that claudeMdExcludes names", func() {
		tree := claudeTree("<rules>\n@docs/x.md\n</rules>\n", fstest.MapFS{"docs/x.md": file(""), ".claude/settings.json": file(`{"claudeMdExcludes": ["**/docs/x.md"]}`)})

		expectNoFindings(runOnce(doctor.Input{FS: tree}))
	})

	It("does not count toward the imports that max_edges bounds", func() {
		tree := claudeTree("<rules>\n"+strings.Repeat("@team/lead @docs/x.md @docs/y.md\n", 9)+"</rules>\n\n@./gone.md\n", present)

		report := runOnce(doctor.Input{FS: tree, Limits: doctor.Limits{MaxEdges: 2}})

		Expect(report.Complete).To(BeTrue())
		Expect(subjectsOf(report, malformedImport)).To(ConsistOf("docs/x.md", "docs/y.md", "./gone.md"))
	})
})
