package noshow_test

import (
	"context"
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("What noshow/broken-reference costs and how much it reports", func() {
	Describe("max_findings_per_rule", func() {
		// The import checks read CLAUDE.md first, so a cut in the order files are read would keep its links.
		tree := fstest.MapFS{"CLAUDE.md": file("[a](c1.md) [a](c2.md)\n"), "AGENTS.md": file("[a](a1.md) [a](a2.md)\n")}

		It("keeps the first findings by location and counts the rest in one notice that marks the run incomplete", func() {
			report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFindingsPerRule: 1}})

			Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"a1.md"}))
			Expect(report.Notices).To(ContainElement(notice(noshow.NoticeLimitReached, ".", true,
				noshow.NoticeDetail{Limit: "max_findings_per_rule", Value: 1, RuleID: brokenReference, Count: 3})))
		})

		It("keeps every finding, and gives no notice, at exactly the limit", func() {
			report := runOnce(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFindingsPerRule: 4}})

			Expect(subjectsOf(report, brokenReference)).To(Equal([]string{"a1.md", "a2.md", "c1.md", "c2.md"}))
			Expect(report.Notices).To(Equal([]noshow.Notice{}))
		})

		It("gives a kept finding the fingerprint it has without the cut", func() {
			same := fstest.MapFS{"AGENTS.md": file(strings.Repeat("[a](gone.md)\n", 6))}

			whole := findingsOf(runOnce(noshow.Input{FS: same}), brokenReference)
			cut := findingsOf(runOnce(noshow.Input{FS: same, Limits: noshow.Limits{MaxFindingsPerRule: 2}}), brokenReference)

			Expect(cut).To(Equal(whole[:2]))
		})

		It("counts every finding left out, however many times the findings are cut while they are kept", func() {
			nine := fstest.MapFS{"AGENTS.md": file(strings.Repeat("[a](gone.md)\n", 9))}

			report := runOnce(noshow.Input{FS: nine, Limits: noshow.Limits{MaxFindingsPerRule: 1}})

			Expect(report.Notices).To(ContainElement(HaveField("Detail", HaveField("Count", 8))))
		})
	})

	DescribeTable("the work of scanning hostile text grows with its length, not faster",
		func(unit string) {
			work := func(times int) int {
				_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: agentsTree(strings.Repeat(unit, times)+"](\n\n[a](gone.md)\n", nil)})
				Expect(err).NotTo(HaveOccurred())
				return steps
			}

			small, large := work(4_000), work(16_000)

			Expect(large).To(BeNumerically("<=", 5*small+100))
		},
		Entry("targets that never end", "[a]("),
		Entry("targets with an open parenthesis each", "[a](x("),
		Entry("open brackets", "["),
		Entry("open brackets, then closing ones with an open target", "[[](("),
		Entry("angle brackets that never close", "[a](<"),
		Entry("titles that never end", "[a](x \""),
		Entry("titles of both quotes", "[a](x \"[a](x '"),
		Entry("comments that never end", "<!-- "),
		Entry("backslashes", "[a](\\"),
		Entry("blank lines", "[a](\n\n"),
		Entry("backtick runs, each longer than the last", "`` ` ``` "),
		Entry("backtick runs in targets", "[a](`"),
		Entry("block quotes in block quotes", "> "),
		Entry("bullets in bullets", "- "),
		Entry("bullets in bullets, then blank lines", "- a\n"+strings.Repeat("  ", 20)+"\n\n"),
		Entry("comments inside a paragraph that never end", "](<!-- "),
		Entry("comments that start a line and end it", "<!-- -->\n"),
		Entry("indented lines", "        \t \t x\n"),
		Entry("entities", "[a](&amp;&#)"),
	)

	It("costs one scan of the lines and no more for each of the lists and quotes they are in, 32 deep at most", func() {
		_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: agentsTree(strings.Repeat("- ", 50_000)+"x\n"+strings.Repeat("\n", 200_000)+"[a](gone.md)\n", nil)})
		Expect(err).NotTo(HaveOccurred())

		Expect(steps).To(BeNumerically("<", 100_000))
	})

	It("takes no longer for each missing target when .gitmodules names many folders", func() {
		var links, modules strings.Builder
		for i := range 20_000 {
			fmt.Fprintf(&links, "[a](a/b/%d)\n", i)
		}
		modules.WriteString("[submodule \"x\"]\n")
		for i := range 60_000 {
			fmt.Fprintf(&modules, "path=v/%d\n", i)
		}
		tree := agentsTree(links.String(), fstest.MapFS{".gitmodules": file(modules.String())})

		var report noshow.Report

		took := runTime(10*longestCheckGap, func() { report = runOnce(noshow.Input{FS: tree}) },
			func() { Expect(findingsOf(report, brokenReference)).To(HaveLen(1000)) })

		Expect(took).To(BeNumerically("<", 10*longestCheckGap), "each target is compared with each folder")
	})

	It("decides one missing target once, however many references name it", func() {
		tree := agentsTree(strings.Repeat("[a](gone.md)\n", 3_000), fstest.MapFS{".gitignore": file(strings.Repeat("never*x\n", 500))})

		_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: tree})

		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(BeNumerically("<", 30_000))
	})

	DescribeTable("counts a step for each part of what a missing target takes (review round 3, R3-L9)",
		func(content, other string, more fstest.MapFS, atLeast int) {
			work := func(content string) int {
				_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: agentsTree(content, more)})
				Expect(err).NotTo(HaveOccurred())
				return steps
			}

			Expect(work(content) - work(other)).To(BeNumerically(">=", atLeast))
		},
		Entry("each folder above it, for .gitmodules", distinctLinks(100, 200), distinctLinks(100, 1),
			fstest.MapFS{".gitmodules": file("[submodule \"x\"]\npath = " + strings.Repeat("v/", 200) + "v\n"), ".gitignore": file("")}, 2*100*199),
		Entry("each folder above it, for the ignore rules", distinctLinks(100, 200), distinctLinks(100, 1), nil, 100*199),
		Entry("each 256 bytes of a file with no link", strings.Repeat("a", 256_000), "", nil, 3_000),
	)

	DescribeTable("counts one long link while it reads it, and not only at its end (#1466)", func(link string) {
		Expect(noshow.LongestLinkRead(link)).To(BeNumerically("<=", 8<<10))
	},
		Entry("its target", "[a]("+strings.Repeat("a/", 100_000)+")"),
		Entry("its target in angle brackets", "[a](<"+strings.Repeat("a/", 100_000)+">)"),
		Entry("its title", "[a](b '"+strings.Repeat("a ", 100_000)+"')"),
		Entry("the spaces before its target", "[a]("+strings.Repeat(" ", 200_000)+"b)"),
	)

	DescribeTable("counts a long target while it decodes it (#1466)", func(unit string) {
		target := strings.Repeat(unit, 200_000/len(unit))

		longest, counted := noshow.LongestTargetDecoding(target)

		Expect(longest).To(BeNumerically("<=", 8<<10))
		Expect(counted).To(BeNumerically(">=", len(target)))
	},
		Entry("percent-encoded", "%61/"),
		Entry("entities", "&amp;/"),
		Entry("backslash escapes", `\!/`),
	)

	It("counts each frontmatter value as more than its bytes, since each is looked at on its own (#1466)", func() {
		work := func(values int) int {
			_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: agentsTree("---\nsee: ["+strings.Repeat("a,", values)+"a]\n---\n", nil)})
			Expect(err).NotTo(HaveOccurred())
			return steps
		}
		unread := func(values int) int {
			_, steps, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: agentsTree("---\nsay: ["+strings.Repeat("a,", values)+"a]\n---\n", nil)})
			Expect(err).NotTo(HaveOccurred())
			return steps
		}

		Expect(work(30_000) - unread(30_000)).To(BeNumerically(">=", 30_000/16))
	})

	It("counts the scan of a target, so a deadline lands inside a file of them", func() {
		_, plain, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: agentsTree(strings.Repeat("a", 256_000), nil)})
		Expect(err).NotTo(HaveOccurred())
		_, open, err := noshow.RunCountingWork(context.Background(), noshow.Input{FS: agentsTree(strings.Repeat("[a]((", 256_000/5), nil)})
		Expect(err).NotTo(HaveOccurred())

		Expect(open).To(BeNumerically(">", 4*plain))
	})

	It("returns the findings it had when the run's context ends among the links (DR-13)", func() {
		var content strings.Builder
		for i := range 3_000 {
			fmt.Fprintf(&content, "[a](gone-%04d.md)\n", i)
		}
		calls := &errCalls{after: 12}

		report, err := noshow.Run(calls.context(), noshow.Input{FS: agentsTree(content.String(), nil)})

		Expect(err).To(MatchError(context.Canceled))
		Expect(report.Complete).To(BeFalse())
		found := findingsOf(report, brokenReference)
		Expect(found).NotTo(BeEmpty())
		Expect(len(found)).To(BeNumerically("<", 1_000))
	})

	DescribeTable("reports no reference whose check the end of the context cut short",
		func(target string) {
			var content strings.Builder
			content.WriteString("[b](lost.md)\n")
			for i := range 3_000 {
				fmt.Fprintf(&content, "[a]("+target+")\n", i)
			}
			tree := agentsTree(content.String(), fstest.MapFS{
				".gitignore":  file("build/\n" + strings.Repeat("never\n", 5)),
				".gitmodules": file("[submodule \"x\"]\npath = vendor/lib\n"),
			})

			kept := 0
			for after := range 200 {
				report, _ := noshow.Run((&errCalls{after: after}).context(), noshow.Input{FS: tree})

				subjects := subjectsOf(report, brokenReference)
				Expect(subjects).To(Or(BeEmpty(), Equal([]string{"lost.md"})))
				kept += len(subjects)
			}
			Expect(kept).NotTo(BeZero(), "no cut landed after the first reference was decided")
		},
		Entry("among ignore rules", "%d/build/gone.md"),
		Entry("among submodules", "vendor/lib/%d.md"),
	)
})

// distinctLinks returns n links to different missing files, each below depth folders of its own.
func distinctLinks(n, depth int) string {
	var links strings.Builder
	for i := range n {
		fmt.Fprintf(&links, "[a](%d%s/x.md)\n", i, strings.Repeat("/a", depth-1))
	}
	return links.String()
}
