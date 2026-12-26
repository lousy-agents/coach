package doctor_test

import (
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/doctor"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Claude @import tokens follow Claude Code's grammar (DR-17, AC-6.8)", func() {
	DescribeTable("which text in a Claude instruction file is an import of a missing file",
		func(content string, missing []string) {
			report := runOnce(doctor.Input{FS: claudeTree(content, nil)})

			Expect(subjectsOf(report, malformedImport)).To(Equal(missing))
		},
		Entry("an @path at the start of a line", "@docs/missing.md\n", []string{"docs/missing.md"}),
		Entry("an escaped space, which stays in the path", `@Design\ Docs/x.md`+"\n", []string{"Design Docs/x.md"}),
		Entry("a path that runs to the next space, without the comma after .md", "Read @./notes.md, then\n", []string{"./notes.md"}),
		Entry("a double-quoted path, which is not an import", `@"x.md"`+"\n", []string{}),
		Entry("a single-quoted path, which is not an import", "@'x.md'\n", []string{}),
		Entry("an import inside a code span, which is not one", "Use `@x.md` here\n", []string{}),
		Entry("an import inside a double-backtick code span", "Use ``a @./x.md b`` here\n", []string{}),
		Entry("an import inside a code span over two lines", "Use `a\n@./x.md b` here\n", []string{}),
		Entry("an import between runs of backticks of different lengths, which are text", "Use ``a @./x.md b` here\n", []string{"./x.md"}),
		Entry("an import right after a code span", "`a`@x.md\n", []string{"x.md"}),
		Entry("an import inside a backtick fence", "```md\n@x.md\n```\n", []string{}),
		Entry("an import inside a tilde fence", "~~~\n@x.md\n~~~\n", []string{}),
		Entry("an import after a fence closes", "```\n@x.md\n```\n@y.md\n", []string{"y.md"}),
		Entry("an import below a fence that never closes, which runs to the end", "```\n@x.md\n", []string{}),
		Entry("imports in the middle of a line, where @reviewer is prose", "See @./x.md, ask @y.md or ping @reviewer\n", []string{"./x.md", "y.md"}),
		Entry("an @ that follows a character other than whitespace", "a@x.md (@y.md)\n", []string{}),
		Entry("a line-start token that has no extension or prefix, which may be prose", "@reviewer\n", []string{}),
		Entry("a token after three spaces", "   @x.md\n", []string{"x.md"}),
		Entry("a token that goes on a list item after one space", "- a\n @x.md\n", []string{"x.md"}),
		Entry("a token that goes on a paragraph after four spaces", "a\n    @x.md\n", []string{"x.md"}),
		Entry("a token that goes on a list item after a tab", "- a\n\t@x.md\n", []string{"x.md"}),
		Entry("a token in a list item's own paragraph, four spaces in", "- a\n\n    @x.md\n", []string{"x.md"}),
		Entry("a token in an indented code block", "a\n\n    @x.md\n", []string{}),
		Entry("a token in an indented code block, with ./", "    @./x.md\n", []string{}),
		Entry("a token in a code block made with a tab", "\t@./x.md\n", []string{}),
		Entry("a token in a list item's code block", "- a\n\n      @./x.md\n", []string{}),
		Entry("an indented import inside a fence", "```\n  @x.md\n```\n", []string{}),
		Entry("an import after a BOM, at the start of the first line", "\uFEFF@x.md\n", []string{"x.md"}),
		Entry("imports on CRLF lines", "@a.md\r\n@b.md\r\n", []string{"a.md", "b.md"}),
		Entry("an import inside a fence indented two spaces, as in a list item (review round 1, M4)", "- item\n\n  ```\n  @x.md\n  ```\n", []string{}),
		Entry("an import inside a fence indented three spaces (M4)", "   ~~~\n@x.md\n   ~~~\n", []string{}),
		Entry("an import between two indented code blocks of backticks, which are no fence (M4)", "    ```\n@x.md\n\n    ```\n", []string{"x.md"}),
		Entry("an import inside a fence whose closer is indented (M4)", "```\n@x.md\n   ```\n", []string{}),
		Entry("an import inside a code span, where the span alone hides it (review round 1, M8)", "Use `x @./x.md y` here\n", []string{}),
		Entry("a doubled @, which starts no path (M9)", "@@x.md\n", []string{}),
		Entry("an import below a shorter run, which closes no fence", "`````\n@x.md\n```\n@y.md\n", []string{}),
		Entry("an import below a closer with text after it, which closes nothing (M9)", "```\n@x.md\n``` x\n@y.md\n", []string{}),
		Entry("an import inside a fence that follows a code span (M9)", "` @./a.md y`\n```\n@x.md\n```\n", []string{}),
		Entry("an import in a comment on one line", "<!-- @./x.md -->\n", []string{}),
		Entry("an import in a comment over several lines", "<!--\n\n@./x.md\n\n-->\n@y.md\n", []string{"y.md"}),
		Entry("an import after a comment on its line", "<!-- a --> @x.md\n", []string{"x.md"}),
		Entry("an import in a comment inside a paragraph", "a <!-- @./x.md --> b\n", []string{}),
		Entry("an import in a <details> block", "<details>\n@./x.md\n</details>\n", []string{}),
		Entry("an import in a <details> block below a blank line, which is Markdown again", "<details>\n\n@x.md\n\n</details>\n", []string{"x.md"}),
		Entry("an import in a <pre> block, blank lines and all", "<pre>\n\n@./x.md\n\n</pre>\n@y.md\n", []string{"y.md"}),
		Entry("an import below a line that holds only a tag", "<custom-tag a='b' c>\n@./x.md\n", []string{}),
		Entry("an import below a line that holds only a tag, in a paragraph", "a\n<custom-tag>\n@x.md\n", []string{"x.md"}),
		Entry("an import in a processing instruction, a declaration and a CDATA section", "<?a\n@./x.md\n?>\n<!A\n@./y.md\n>\n<![CDATA[\n@./z.md\n]]>\n@w.md\n", []string{"w.md"}),
		Entry("an import in a tag's attribute", "a <a title=' @./x.md '>b</a>\n", []string{}),
		Entry("an import between two tags in a sentence, which is text", "a <b>@x.md</b> c\n", []string{"x.md"}),
		Entry("an import after a < that opens no tag", "a < @x.md > b\n", []string{"x.md"}),
		Entry("an import in a web address in angle brackets", "<http://example.com/ @./x.md >\n<http://example.com/@./y.md>\n", []string{"./x.md"}),
		Entry("an import in emphasis", "**@x.md** and _@y.md_ and ***@z.md***\n", []string{"x.md", "y.md", "z.md"}),
		Entry("an import after ** that opens no emphasis", "**@x.md is\n\na**@y.md** b\n", []string{}),
		Entry("an import in a link's text", "[@x.md](u) and [see @y.md][r]\n\n[r]: u\n", []string{"x.md", "y.md"}),
		Entry("an import after a [ that opens no link", "[@x.md] a\n", []string{}),
		Entry("an import in a link's address or title, and in an image", "[a](@./x.md) [b](u 't @./y.md') ![c @./z.md](u)\n", []string{}),
		Entry("an import in a link definition", "[a]: @./x.md\n[b]: u\n  'see @./y.md'\n@z.md\n", []string{"z.md"}),
		Entry("an import in a line that only starts like a definition", "[a]: u and @x.md\n", []string{"x.md"}),
		Entry("an import after a backslash and punctuation", `\*@x.md`+"\n", []string{"x.md"}),
		Entry("an @ with a backslash before it", `\@./x.md and \\@y.md`+"\n", []string{"y.md"}),
		Entry("an import nested deeper than 32 quotes, which is read as code", strings.Repeat(">", 33)+" @./x.md\n", []string{}),
		Entry("an import nested 32 quotes deep", strings.Repeat(">", 32)+" @x.md\n", []string{"x.md"}),
	)

	When("an import's target exists", func() {
		It("finds an import after a link definition's title that goes on for thousands of letters", func() {
			report := runOnce(doctor.Input{FS: claudeTree("[a]: b \"c\n"+strings.Repeat("d", 9_000)+"\n@gone.md\n", nil)})

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
		})

		It("reports no finding for an escaped space that names the file", func() {
			report := runOnce(doctor.Input{FS: claudeTree(`@Design\ Docs/x.md`, fstest.MapFS{"Design Docs/x.md": file("")})})

			expectNoFindings(report)
		})

		It("gives an indented import of a missing file a finding of high confidence, as at a line start (Q25)", func() {
			report := runOnce(doctor.Input{FS: claudeTree("- item\n  @gone.md\n", nil)})

			Expect(report.Findings).To(HaveLen(1))
			Expect(report.Findings[0].Confidence).To(Equal(doctor.ConfidenceHigh))
			Expect(report.Findings[0].Range).To(Equal(&doctor.Range{StartLine: 2, EndLine: 2, StartColumn: 3, EndColumn: 11}))
		})

		It("reports no finding for a mid-line token with no prefix that names a file, which it follows", func() {
			report := runOnce(doctor.Input{FS: claudeTree("See @AGENTS.md\n", fstest.MapFS{"AGENTS.md": file("@gone.md\n")})})

			Expect(edgeStatuses(report)).To(ContainElement([2]string{"AGENTS.md", string(doctor.EdgeOK)}))
			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
		})
	})

	When("only one rule keeps a token from being an import (review round 1, M8, M9)", func() {
		It("drops a quoted path, though a file has that name", func() {
			report := runOnce(doctor.Input{FS: claudeTree("@'notes.md\n@\"memo.md\n@`todo.md\n", fstest.MapFS{"'notes.md": file(""), "\"memo.md": file(""), "`todo.md": file("")})})

			Expect(report.Facts.Edges).To(BeEmpty())
		})

		It("leaves a token that starts with / and has no extension alone as prose, wherever it stands", func() {
			report := runOnce(doctor.Input{FS: claudeTree("Use the @/components alias\n\n@/components\n", nil)})

			expectNoFindings(report)
			Expect(report.Facts.Edges).To(BeEmpty())
		})

		DescribeTable("drops a path that starts as none does for Claude Code, though a file has that name", func(name string) {
			report := runOnce(doctor.Input{FS: claudeTree("a @"+name+" b\n", fstest.MapFS{name: file("")})})

			Expect(report.Facts.Edges).To(BeEmpty())
		},
			Entry(nil, "~x.md"), Entry(nil, "%x.md"), Entry(nil, "+x.md"), Entry(nil, "(x.md"), Entry(nil, "é.md"), Entry(nil, ":x.md"),
		)

		DescribeTable("drops a token with no path in it", func(token string) {
			report := runOnce(doctor.Input{FS: claudeTree("a "+token+" b\n", nil)})

			Expect(report.Facts.Edges).To(BeEmpty())
		},
			Entry(nil, "@"), Entry(nil, "@/"), Entry(nil, "@~"), Entry(nil, "@#x.md"), Entry(nil, `@\ x.md`),
		)
	})

	Describe("an import chain, which Claude Code expands for four hops", func() {
		chain := func(hops int, last string) fstest.MapFS {
			tree := fstest.MapFS{}
			names := []string{"CLAUDE.md", "a.md", "b.md", "c.md", "d.md", "e.md"}
			for hop := range hops - 1 {
				tree[names[hop]] = file("@" + names[hop+1] + "\n")
			}
			tree[names[hops-1]] = file("@" + last + "\n")
			return tree
		}

		It("follows a chain of 4 hops to the missing file at its end", func() {
			report := runOnce(doctor.Input{FS: chain(4, "missing.md")})

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"missing.md"}))
			Expect(findingsOf(report, malformedImport)[0].Path).To(Equal("c.md"))
		})

		It("does not follow the fifth hop of a chain of 5, which Claude Code does not load, and reports it as too deep, which blocks (consensus panel round 22)", func() {
			report := runOnce(doctor.Input{FS: chain(5, "missing.md")})

			Expect(report.Findings).To(HaveLen(1))
			finding := report.Findings[0]
			Expect([]any{finding.RuleID, finding.Path, finding.Subject.Text, finding.Blocking, finding.Severity}).To(Equal(
				[]any{"doctor/too-deep-claude-import", "d.md", "missing.md", true, doctor.SeverityHigh}))
			Expect(edgeStatuses(report)).To(ContainElement([2]string{"missing.md", string(doctor.EdgeTooDeep)}))
			Expect(report.Complete).To(BeTrue())
		})

		It("gives no too-deep finding for a file another route reaches within four hops (Q23)", func() {
			tree := chain(5, "a.md")

			report := runOnce(doctor.Input{FS: tree})

			Expect(report.Findings).To(BeEmpty())
			Expect(edgeStatuses(report)).To(ContainElement([2]string{"a.md", string(doctor.EdgeTooDeep)}))
		})

		It("records no too-deep edge for a token past the fourth hop that is not clearly a path (M9)", func() {
			report := runOnce(doctor.Input{FS: chain(5, "reviewer")})

			expectNoFindings(report)
			Expect(edgeStatuses(report)).NotTo(ContainElement([2]string{"reviewer", string(doctor.EdgeTooDeep)}))
		})

		It("names the file a too-deep import resolves to, so an agent can tell why it got no finding (review round 1, L8)", func() {
			tree := chain(5, "a.md")

			report := runOnce(doctor.Input{FS: tree})

			deep := report.Facts.Edges[len(report.Facts.Edges)-1]
			Expect([]any{deep.Status, deep.To}).To(Equal([]any{doctor.EdgeTooDeep, "a.md"}))
		})

		It("stops at a cycle and reports nothing for it", func() {
			report := runOnce(doctor.Input{FS: fstest.MapFS{"CLAUDE.md": file("@a.md\n"), "a.md": file("@CLAUDE.md\n")}})

			expectNoFindings(report)
			Expect(report.Complete).To(BeTrue())
		})
	})

})
