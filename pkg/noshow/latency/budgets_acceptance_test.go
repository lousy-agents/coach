package latency_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func runsOf(d time.Duration, n int) sample {
	s := make(sample, n)
	for i := range s {
		s[i] = d
	}
	return s
}

var _ = Describe("the slowest p95 that passes", func() {
	DescribeTable("is one and a half times the budget, or the ceiling of a budget that has one", func(allowed budget, limit time.Duration) {
		Expect(allowed.limit()).To(Equal(limit))
	},
		Entry("a check of one file", editBudget, 7500*time.Microsecond),
		Entry("a full scan of up to 5,000 entries", fullScanBudget, 150*time.Millisecond),
		Entry("a hook in its own process", hookBudget, 10*time.Millisecond),
		Entry("a full scan of 50,000 entries with ParallelReads (#1509)", largeFullScanBudget, 450*time.Millisecond),
	)
})

var _ = Describe("the verdict on 20 runs of a call", func() {
	allowed := budget{p95: 100 * time.Millisecond}
	slow := append(runsOf(10*time.Millisecond, 18), 150*time.Millisecond)

	DescribeTable("rests on the second slowest, and fails above one and a half times the budget", func(s sample, verdict bool) {
		Expect(s).To(HaveLen(timedRuns))
		Expect(s.isWithin(allowed.limit())).To(Equal(verdict))
	},
		Entry("one stall of the runner, however long, fails nothing", append(runsOf(10*time.Millisecond, 19), time.Hour), true),
		Entry("two do", append(runsOf(10*time.Millisecond, 18), time.Hour, time.Hour), false),
		Entry("the second slowest at the limit passes", append(slow[:19:19], time.Hour), true),
		Entry("just over it fails", append(runsOf(10*time.Millisecond, 18), 150*time.Millisecond+1, 150*time.Millisecond+1), false),
	)
})
