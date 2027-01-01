package noshow_test

import (
	"context"
	"fmt"
	"strings"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/noshow"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The time that working out the folders for claudeMdExcludes takes (review of coach PR 1481, H3 and M1)", func() {
	withMemoryFiles := func(count int, patterns ...string) fstest.MapFS {
		tree := fstest.MapFS{"CLAUDE.md": file("Text.\n"), sharedSettings: excludingSettings(patterns...)}
		for i := range count {
			tree[fmt.Sprintf("packages/p%d/CLAUDE.md", i)] = file("Text.\n")
		}
		return tree
	}

	DescribeTable("never keeps the run from its deadline, whatever the patterns",
		func(files int, pattern string) {
			tree := withMemoryFiles(files, pattern)

			gap := longestGap(func(ctx context.Context) {
				_, err := noshow.Run(ctx, noshow.Input{FS: tree})
				Expect(err).NotTo(HaveOccurred())
			})

			Expect(gap).To(BeNumerically("<", longestCheckGap))
		},
		Entry("one that many folders lead into, a long name after it", 50, "**/*a"+strings.Repeat("?", 200)+"/"+strings.Repeat("x", 15_000)),
		Entry("one that thousands of folders tell apart", 60, "**/*a??????????????/CLAUDE.md"),
		Entry("a long name", 60, "**/"+strings.Repeat("a", 15_000)+"/CLAUDE.md"),
		Entry("many ranges", 60, "**/"+strings.Repeat("[a-c]*", 200)+"/CLAUDE.md"),
	)

	It("ends the run with the context's error once the deadline has passed", func() {
		tree := withMemoryFiles(50, "**/*a"+strings.Repeat("?", 200)+"/"+strings.Repeat("x", 15_000))
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()

		_, err := noshow.Run(ctx, noshow.Input{FS: tree})

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	DescribeTable("is short enough for an ordinary list in a large repository to be decided, so the run is complete",
		func(files int, patterns ...string) {
			Expect(runOnce(noshow.Input{FS: withMemoryFiles(files, patterns...)}).Complete).To(BeTrue())
		},
		Entry("five usual patterns", 300, "**/legacy/CLAUDE.md", "**/packages/old/CLAUDE.md", "**/vendor/**", "**/third_party/**/CLAUDE.md", "**/apps/web/.claude/rules/**"),
		Entry("two packages", 300, "**/packages/legacy/**", "**/packages/old/CLAUDE.md"),
		Entry("another team's folder", 300, "**/other-team/**"),
		Entry("one old folder", 500, "**/legacy/CLAUDE.md"),
		Entry("four packages by the repository's own name (round 2 of the review, R2-M1)", 60, "**/monorepo/packages/p1/CLAUDE.md", "**/monorepo/packages/p2/CLAUDE.md", "**/monorepo/packages/p3/CLAUDE.md", "**/monorepo/packages/p4/CLAUDE.md"),
		Entry("six packages by their path on one machine", 60, "/home/me/monorepo/packages/p1/CLAUDE.md", "/home/me/monorepo/packages/p2/CLAUDE.md", "/home/me/monorepo/packages/p3/CLAUDE.md",
			"/home/me/monorepo/packages/p4/CLAUDE.md", "/home/me/monorepo/packages/p5/CLAUDE.md", "/home/me/monorepo/packages/p6/CLAUDE.md"),
	)

	DescribeTable("ends before every folder was looked at for the most costly patterns, and the run says that it is incomplete",
		func(patterns ...string) {
			report := runOnce(noshow.Input{FS: withMemoryFiles(60, patterns...)})

			Expect(unverifiedIn(report)).To(ContainElement(unverified(excludesPlace, sharedSettings, true)))
			Expect(report.Complete).To(BeFalse())
		},
		Entry("one alone", "**/*a"+strings.Repeat("?", 24)+"/CLAUDE.md"),
		Entry("two that are cheap one by one", "**/*q?????????/CLAUDE.md", "**/*v?????????/packages/p1/CLAUDE.md"),
	)

	It("is enough for each of those two alone", func() {
		for _, pattern := range []string{"**/*q?????????/CLAUDE.md", "**/*v?????????/packages/p1/CLAUDE.md"} {
			Expect(runOnce(noshow.Input{FS: withMemoryFiles(60, pattern)}).Complete).To(BeTrue())
		}
	})
})
