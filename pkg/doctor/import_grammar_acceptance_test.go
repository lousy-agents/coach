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
		Entry("an indented token with no path prefix, which is mid-line and may be prose", "\t@x.md\n", []string{}),
		Entry("an indented import with a path prefix", "\t@./x.md\n", []string{"./x.md"}),
		Entry("an import after a BOM, at the start of the first line", "\uFEFF@x.md\n", []string{"x.md"}),
		Entry("imports on CRLF lines", "@a.md\r\n@b.md\r\n", []string{"a.md", "b.md"}),
	)

	When("an import's target exists", func() {
		It("reports no finding for an escaped space that names the file", func() {
			report := runOnce(doctor.Input{FS: claudeTree(`@Design\ Docs/x.md`, fstest.MapFS{"Design Docs/x.md": file("")})})

			expectNoFindings(report)
		})

		It("reports no finding for a mid-line token with no prefix that names a file, which it follows", func() {
			report := runOnce(doctor.Input{FS: claudeTree("See @AGENTS.md\n", fstest.MapFS{"AGENTS.md": file("@gone.md\n")})})

			Expect(edgeStatuses(report)).To(ContainElement([2]string{"AGENTS.md", string(doctor.EdgeOK)}))
			Expect(subjectsOf(report, malformedImport)).To(Equal([]string{"gone.md"}))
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

		It("does not follow the fifth hop of a chain of 5, which Claude Code does not load", func() {
			report := runOnce(doctor.Input{FS: chain(5, "missing.md")})

			Expect(report.Findings).To(BeEmpty())
			Expect(edgeStatuses(report)).To(ContainElement([2]string{"missing.md", string(doctor.EdgeTooDeep)}))
			Expect(report.Complete).To(BeTrue())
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
})
