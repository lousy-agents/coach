package doctor_test

import (
	"context"
	"fmt"
	"strings"
	"testing/fstest"
	"time"

	"github.com/lousy-agents/coach/pkg/doctor"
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
			tree, gap := withMemoryFiles(files, pattern), newGapContext()

			_, err := doctor.Run(gap, doctor.Input{FS: tree})

			Expect(err).NotTo(HaveOccurred())
			Expect(gap.longestUntilNow()).To(BeNumerically("<", longestCheckGap))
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

		_, err := doctor.Run(ctx, doctor.Input{FS: tree})

		Expect(err).To(MatchError(context.DeadlineExceeded))
	})

	DescribeTable("is short enough for an ordinary list in a large repository to be decided, so the run is complete",
		func(files int, patterns ...string) {
			Expect(runOnce(doctor.Input{FS: withMemoryFiles(files, patterns...)}).Complete).To(BeTrue())
		},
		Entry("five usual patterns", 300, "**/legacy/CLAUDE.md", "**/packages/old/CLAUDE.md", "**/vendor/**", "**/third_party/**/CLAUDE.md", "**/apps/web/.claude/rules/**"),
		Entry("two packages", 300, "**/packages/legacy/**", "**/packages/old/CLAUDE.md"),
		Entry("another team's folder", 300, "**/other-team/**"),
		Entry("one old folder", 500, "**/legacy/CLAUDE.md"),
	)
})
