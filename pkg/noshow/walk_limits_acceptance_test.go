package noshow_test

import (
	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("noshow.Run's walk limits", func() {
	When("the tree has more entries than max_entries", func() {
		It("stops after that many, with a limit-reached notice naming the limit, its value and the directory it cut (AC-3.2)", func() {
			report := runListing(noshow.Input{FS: treeOf("a.md", "b.md", "c.md", "d.md"), Limits: noshow.Limits{MaxEntries: 3}})

			Expect(report.Facts.Files).To(Equal([]string{"a.md", "b.md", "c.md"}))
			expectNotices(report, limitReached(".", "max_entries", 3))
			Expect(report.Complete).To(BeFalse())
			Expect(report.IncompleteCauses).To(Equal([]noshow.IncompleteCause{{Code: noshow.NoticeLimitReached, Count: 1}}))
		})

		It("counts directories as entries, and names the directory whose listing it cut", func() {
			report := runListing(noshow.Input{FS: treeOf("a/x.md", "b.md"), Limits: noshow.Limits{MaxEntries: 1}})

			Expect(report.Facts.Files).To(BeEmpty())
			expectNotices(report, limitReached("a", "max_entries", 1))
		})
	})

	When("the tree has exactly max_entries entries", func() {
		It("walks them all and is complete", func() {
			report := runListing(noshow.Input{FS: treeOf("a.md", "b.md", "c.md"), Limits: noshow.Limits{MaxEntries: 3}})

			Expect(report.Facts.Files).To(Equal([]string{"a.md", "b.md", "c.md"}))
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("a directory lies deeper than max_depth", func() {
		It("does not enter it, and names each directory it left out in a limit-reached notice (AC-3.2)", func() {
			tree := treeOf("a/x.md", "a/b/y.md", "a/c/z.md", "top.md")

			report := runListing(noshow.Input{FS: tree, Limits: noshow.Limits{MaxDepth: 1}})

			Expect(report.Facts.Files).To(Equal([]string{"a/x.md", "top.md"}))
			expectNotices(report, limitReached("a/b", "max_depth", 1), limitReached("a/c", "max_depth", 1))
		})
	})

	When("every directory lies within max_depth", func() {
		It("is complete", func() {
			report := runListing(noshow.Input{FS: treeOf("a/x.md", "a/b/y.md"), Limits: noshow.Limits{MaxDepth: 2}})

			Expect(report.Facts.Files).To(Equal([]string{"a/b/y.md", "a/x.md"}))
			Expect(report.Complete).To(BeTrue())
		})
	})

	When("a directory the spec skips lies deeper than max_depth", func() {
		It("gives no limit-reached notice, because the walk would not have entered it anyway", func() {
			report := runListing(noshow.Input{FS: treeOf("a/x.md", "a/node_modules/y.md"), Limits: noshow.Limits{MaxDepth: 1}})

			Expect(report.Complete).To(BeTrue())
		})
	})

	When("a limit cuts the walk and the FS lists directories in another order", func() {
		DescribeTable("keeps the same paths and notices, so which paths survive depends only on the tree and the limits (AC-3.3)",
			func(limits noshow.Limits) {
				tree := treeOf("a/x.md", "a/b/y.md", "c.md", "d/e/f.md", "g.md")

				sorted := runListing(noshow.Input{FS: tree, Limits: limits})
				reversed := runListing(noshow.Input{FS: reversedListingFS{tree}, Limits: limits})

				Expect(reportJSON(reversed)).To(Equal(reportJSON(sorted)))
				Expect(sorted.Complete).To(BeFalse())
			},
			Entry("max_entries", noshow.Limits{MaxEntries: 4}),
			Entry("max_depth", noshow.Limits{MaxDepth: 1}),
		)
	})
})
