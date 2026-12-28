package noshow_test

import (
	"context"
	"fmt"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// budgetTree holds a root .gitignore of 2 bytes that ignores a, then sub/.gitignore of 3 bytes and the files after
// it in name order, so a cap between 2 and 4 bytes stops the walk at sub/.gitignore.
func budgetTree() fstest.MapFS {
	return fstest.MapFS{
		".gitignore": gitignore("a\n"), "a": {}, "b.md": {},
		"sub/.gitignore": gitignore("bb\n"), "sub/bb": {}, "sub/c.md": {}, "z.md": {},
	}
}

func ignoreBytesNotice(path string, limit int64) noshow.Notice {
	return notice(noshow.NoticeLimitReached, path, true, noshow.NoticeDetail{Limit: "max_ignore_bytes", Value: limit})
}

var _ = Describe("The run-wide budget of .gitignore bytes, max_ignore_bytes (consensus panel round 10, Q21)", func() {
	It("defaults to 4 MiB and shows in the report's limits", func() {
		report := runOnce(noshow.Input{FS: fstest.MapFS{}})

		Expect(report.Inputs.Limits.MaxIgnoreBytes).To(Equal(int64(4 << 20)))
	})

	It("completes a run whose .gitignore files total exactly the limit", func() {
		report := runListing(noshow.Input{FS: budgetTree(), Limits: noshow.Limits{MaxIgnoreBytes: 5}})

		Expect(report.Complete).To(BeTrue())
		expectNotices(report)
		Expect(report.Facts.Files).To(Equal([]string{".gitignore", "b.md", "sub/.gitignore", "sub/c.md", "z.md"}))
	})

	It("stops the walk at the .gitignore that would pass the limit, with one limit-reached notice there", func() {
		report := runListing(noshow.Input{FS: budgetTree(), Limits: noshow.Limits{MaxIgnoreBytes: 4}})

		Expect(report.Complete).To(BeFalse())
		expectNotices(report, ignoreBytesNotice("sub/.gitignore", 4))
		Expect(report.Facts.Files).To(Equal([]string{".gitignore", "b.md"}))
	})

	It("counts a .gitignore that links reach at several paths once", func() {
		tree := fstest.MapFS{"shared/.gitignore": gitignore("x\n"), "shared/x": {}, "shared/y.md": {},
			"one": link("shared"), "two": link("shared")}

		report := runListing(noshow.Input{FS: tree, Limits: noshow.Limits{MaxIgnoreBytes: 2}})

		Expect(report.Complete).To(BeTrue())
		Expect(report.Facts.Files).To(Equal([]string{"one/.gitignore", "one/y.md", "shared/.gitignore", "shared/y.md", "two/.gitignore", "two/y.md"}))
	})

	It("does not count a .gitignore larger than max_file_bytes, which applies nothing", func() {
		tree := fstest.MapFS{".gitignore": gitignore("too-long-a-file\n"), "sub/.gitignore": gitignore("bb\n"), "sub/bb": {}}

		report := runListing(noshow.Input{FS: tree, Limits: noshow.Limits{MaxFileBytes: 8, MaxIgnoreBytes: 3}})

		expectNotices(report, notice(noshow.NoticeLimitReached, ".gitignore", true, noshow.NoticeDetail{Limit: "max_file_bytes", Value: 8}))
		Expect(report.Facts.Files).To(Equal([]string{".gitignore", "sub/.gitignore"}))
	})

	DescribeTable("counts nothing when the built-in matcher reads no .gitignore",
		func(in noshow.IgnoreInput) {
			report := runOnce(noshow.Input{FS: budgetTree(), Ignore: in, Limits: noshow.Limits{MaxIgnoreBytes: 1}})

			Expect(report.Complete).To(BeTrue())
			expectNotices(report)
		},
		Entry("with filtering off", noshow.IgnoreInput{Disable: true}),
		Entry("with the caller's matcher", noshow.IgnoreInput{Matcher: ignoreNothing{}}),
	)

	It("does not count info/exclude or global excludes content", func() {
		tree := fstest.MapFS{".gitignore": gitignore("c\n"), "a.log": {}, "b.md": {}, "c": {}}

		report := runListing(noshow.Input{FS: tree, Limits: noshow.Limits{MaxIgnoreBytes: 2},
			Ignore: noshow.IgnoreInput{InfoExclude: []byte("a.log\n# a long comment that is far over the limit\n"), GlobalExcludes: []byte("x\n")}})

		Expect(report.Complete).To(BeTrue())
		expectNotices(report)
		Expect(report.Facts.Files).To(Equal([]string{".gitignore", "b.md"}))
	})

	It("reports max_ignore_bytes, not the deadline, when a run with a caller's deadline reaches it", func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()

		report, err := noshow.Run(ctx, noshow.Input{FS: budgetTree(), Limits: noshow.Limits{MaxIgnoreBytes: 4}})

		Expect(err).NotTo(HaveOccurred())
		expectNotices(report, ignoreBytesNotice("sub/.gitignore", 4))
	})

	It("lets the search behind a link treat a .gitignore past the limit as applying nothing, and stops the copy that reaches it", func() {
		// node_modules is skipped by the walk, so only the search and the copy reach its .gitignore.
		tree := fstest.MapFS{
			"apps/web": link("../packages/web"), "packages/web/README.md": {}, "packages/web/lib": link("../../node_modules/lib"),
			"node_modules/lib/.gitignore": gitignore(".claude/\n"), "node_modules/lib/.claude/rules/x.md": {},
		}

		report := runListing(noshow.Input{FS: tree, Limits: noshow.Limits{MaxIgnoreBytes: 8}})

		Expect(report.Complete).To(BeFalse())
		expectNotices(report, ignoreBytesNotice("apps/web/lib/.gitignore", 8))
	})
})

var _ = Describe("Ancestor-only loading under max_ignore_bytes (review round 6, R6-L2)", func() {
	DescribeTable("stops at the .gitignore that would pass the limit, as the walk does",
		func(limit int64, path string, ignored, known bool, notices []noshow.Notice) {
			gotIgnored, gotKnown, gotNotices := noshow.AncestorVerdict(budgetTree(), noshow.IgnoreInput{}, noshow.Limits{MaxIgnoreBytes: limit}, path, false)

			Expect([]bool{gotIgnored, gotKnown}).To(Equal([]bool{ignored, known}))
			Expect(gotNotices).To(ConsistOf(notices))
		},
		Entry("a path below the .gitignore past the limit is not known, nor judged by the rules above it", int64(4), "sub/a",
			false, false, []noshow.Notice{ignoreBytesNotice("sub/.gitignore", 4)}),
		Entry("the same path is known and ignored when the total fits", int64(5), "sub/bb", true, true, []noshow.Notice{}),
		Entry("a path above it is known", int64(4), "a", true, true, []noshow.Notice{}),
	)
})

// heldBehindLinkFiles is how many folders behind one link the over-budget spec gives a 1 MiB .gitignore.
const heldBehindLinkFiles = 6

// overBudgetTree has a link inside a copy to a folder under node_modules, which the walk skips, holding folders s0
// onward, each with a .gitignore of name and content, and an agent file in the last, so the search behind the link
// reads every one of them before it finds a reason to follow the link.
func overBudgetTree(name, content string) fstest.MapFS {
	tree := fstest.MapFS{
		"apps/web": link("../packages/web"), "packages/web/README.md": {}, "packages/web/lib": link("../../node_modules/lib"),
		fmt.Sprintf("node_modules/lib/s%d/.claude/rules/x.md", heldBehindLinkFiles): {},
	}
	for i := range heldBehindLinkFiles {
		tree[fmt.Sprintf("node_modules/lib/s%d/%s", i, name)] = &fstest.MapFile{Data: []byte(content)}
	}
	return tree
}

var _ = Describe("A .gitignore past max_ignore_bytes (review round 6, R6-M1)", Serial, func() {
	It("is neither compiled nor kept, however many the search behind a link reads", func() {
		content := heldFilledTo("?\n")
		held := func(name string) uint64 {
			report, held, err := noshow.RunMeasuringHeld(context.Background(), noshow.Input{FS: overBudgetTree(name, content), Limits: noshow.Limits{MaxIgnoreBytes: 1 << 10}})
			Expect(err).NotTo(HaveOccurred())
			if name == ".gitignore" {
				Expect(report.Notices).To(ContainElement(ignoreBytesNotice("apps/web/lib/s0/.gitignore", 1<<10)))
			}
			return held
		}
		base := held("same-size.txt")

		total := held(".gitignore")

		Expect(total-min(base, total)).To(BeNumerically("<=", 1<<20), "a compiled 1 MiB .gitignore holds about 23 MiB")
	})
})

type ignoreNothing struct{}

func (ignoreNothing) Ignored(string, bool) bool { return false }
