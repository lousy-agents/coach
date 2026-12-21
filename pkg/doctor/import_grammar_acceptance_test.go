package doctor_test

import (
	"context"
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
		Entry("a path that runs to the next space, punctuation included", "Read @./notes.md, then\n", []string{"./notes.md,"}),
		Entry("a double-quoted path, which is not an import", `@"x.md"`+"\n", []string{}),
		Entry("a single-quoted path, which is not an import", "@'x.md'\n", []string{}),
		Entry("an import inside a code span, which is not one", "Use `@x.md` here\n", []string{}),
		Entry("an import inside a double-backtick code span", "Use ``a @./x.md b`` here\n", []string{}),
		Entry("an import inside a backtick fence", "```md\n@x.md\n```\n", []string{}),
		Entry("an import inside a tilde fence", "~~~\n@x.md\n~~~\n", []string{}),
		Entry("an import after a fence closes", "```\n@x.md\n```\n@y.md\n", []string{"y.md"}),
		Entry("an import below a fence that never closes, which hides nothing", "```\n@x.md\n", []string{"x.md"}),
		Entry("a mid-line import with a path prefix", "See @./x.md now\n", []string{"./x.md"}),
		Entry("a mid-line token with no path prefix, which may be prose", "Ask @x.md or ping @reviewer\n", []string{}),
		Entry("an @ that follows a character other than whitespace", "a@x.md (@y.md)\n", []string{}),
		Entry("a line-start token that has no extension or prefix, which may be prose", "@reviewer\n", []string{}),
		Entry("a token after three spaces, which still starts its line (consensus panel round 12, Q25)", "   @x.md\n", []string{"x.md"}),
		Entry("a token after one space on a list continuation line (Q25)", "- a\n @x.md\n", []string{"x.md"}),
		Entry("a token after four spaces, which is mid-line and may be prose (Q25)", "    @x.md\n", []string{}),
		Entry("a token after a tab, which is mid-line and may be prose (Q25)", "\t@x.md\n", []string{}),
		Entry("a token after text and three spaces, which is mid-line", "a   @x.md\n", []string{}),
		Entry("an indented import with a path prefix", "\t@./x.md\n", []string{"./x.md"}),
		Entry("an indented import inside a fence", "```\n  @x.md\n```\n", []string{}),
		Entry("an import after a BOM, at the start of the first line", "\uFEFF@x.md\n", []string{"x.md"}),
		Entry("imports on CRLF lines", "@a.md\r\n@b.md\r\n", []string{"a.md", "b.md"}),
		Entry("an import inside a fence indented two spaces, as in a list item (review round 1, M4)", "- item\n\n  ```\n  @x.md\n  ```\n", []string{}),
		Entry("an import inside a fence indented three spaces (M4)", "   ~~~\n@x.md\n   ~~~\n", []string{}),
		Entry("an import below four spaces and backticks, which are no fence (M4)", "    ```\n@x.md\n    ```\n", []string{"x.md"}),
		Entry("an import inside a fence whose closer is indented (M4)", "```\n@x.md\n   ```\n", []string{}),
		Entry("an import inside a code span, where the span alone hides it (review round 1, M8)", "Use `x @./x.md y` here\n", []string{}),
		Entry("a doubled @, which starts no path (M9)", "@@x.md\n", []string{}),
		Entry("an import inside a fence closed by a shorter run (M9)", "`````\n@x.md\n```\n", []string{}),
		Entry("an import below a fence whose only closer has text after it, which closes nothing (M9)", "```\n@x.md\n``` x\n", []string{"x.md"}),
		Entry("an import inside a fence that follows a code span (M9)", "` @./a.md y`\n```\n@x.md\n```\n", []string{}),
	)

	When("an import's target exists", func() {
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

		It("leaves a mid-line token that starts with / alone as prose", func() {
			report := runOnce(doctor.Input{FS: claudeTree("Use the @/components alias\n", nil)})

			expectNoFindings(report)
			Expect(report.Facts.Edges).To(BeEmpty())
		})

		It("leaves a mid-line token that names a directory alone as prose", func() {
			report := runOnce(doctor.Input{FS: claudeTree("Then see @docs for more\n", fstest.MapFS{"docs/a.txt": file("")})})

			expectNoFindings(report)
			Expect(report.Facts.Edges).To(BeEmpty())
		})
	})

	When("a target holds a backslash outside an escaped space (AC-5.2)", func() {
		It("names the file whose name holds the backslash", func() {
			report := runOnce(doctor.Input{FS: claudeTree(`@docs\a.md`, fstest.MapFS{`docs\a.md`: file("")})})

			expectNoFindings(report)
		})

		It("does not name a file in a folder", func() {
			report := runOnce(doctor.Input{FS: claudeTree(`@docs\a.md`, fstest.MapFS{"docs/a.md": file("")})})

			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{`docs\a.md`}))
		})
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

		It("does not follow the fifth hop of a chain of 5, which Claude Code does not load, and reports it as too deep (consensus panel round 12, Q23)", func() {
			report := runOnce(doctor.Input{FS: chain(5, "missing.md")})

			Expect(report.Findings).To(HaveLen(1))
			finding := report.Findings[0]
			Expect([]any{finding.RuleID, finding.Path, finding.Subject.Text, finding.Blocking, finding.Severity}).To(Equal(
				[]any{"doctor/too-deep-claude-import", "d.md", "missing.md", false, doctor.SeverityMedium}))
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

	It("finds fenced blocks in work linear in the number of fence lines", func() {
		cost := func(fences int) int {
			_, work, err := doctor.RunCountingWork(context.Background(), doctor.Input{FS: claudeTree(strings.Repeat("````\n", fences), nil)})
			Expect(err).NotTo(HaveOccurred())
			return work
		}

		Expect(cost(8000)).To(BeNumerically("<", 3*cost(4000)))
	})

	It("searches for the closers of unclosed fences in work linear in the number of openers (review round 1, M10)", func() {
		cost := func(openers int) int {
			content := strings.Repeat("```````` x\n", openers)
			_, work, err := doctor.RunCountingWork(context.Background(), doctor.Input{FS: claudeTree(content, nil)})
			Expect(err).NotTo(HaveOccurred())
			return work
		}

		Expect(cost(8000)).To(BeNumerically("<", 3*cost(4000)))
		Expect(cost(4000)).To(BeNumerically(">", cost(10)+4000))
	})
})
