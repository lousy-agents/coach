package latency_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a call that takes too long in 20 runs", func() {
	const limit = 5 * time.Millisecond
	twice := budget{ceiling: limit, secondSet: true}

	DescribeTable("is judged by 20 more where its budget says so", func(allowed budget, slowRuns, expectedRuns int, passes bool) {
		runs := 0
		taken := timedAgainstBudget("a call", allowed, func() error {
			if runs++; runs <= slowRuns {
				time.Sleep(limit + time.Millisecond)
			}
			return nil
		})

		Expect(runs).To(Equal(expectedRuns))
		Expect(taken.isWithin(allowed.limit())).To(Equal(passes))
	},
		Entry("and passes when they are fast", twice, timedRuns, 2*timedRuns, true),
		Entry("and fails when they are slow too", twice, 2*timedRuns, 2*timedRuns, false),
		Entry("and not timed again when the first are fast", twice, 0, timedRuns, true),
		Entry("and not timed again under another budget", budget{ceiling: limit}, timedRuns, timedRuns, false),
	)

	It("names both sets when both are too slow", func() {
		both := timedSets{runsOf(6*time.Millisecond, timedRuns), runsOf(7*time.Millisecond, timedRuns)}

		Expect(whatWasOver("a call", twice, both)).To(And(ContainSubstring("p95 6.00 ms"), ContainSubstring("p95 7.00 ms"), ContainSubstring("5ms at most")))
	})

	It("has a second set in a check of one file and in a hook, and none in a full scan", func() {
		Expect([]bool{editBudget.secondSet, hookBudget.secondSet}).To(HaveEach(true))
		Expect([]bool{fullScanBudget.secondSet, largeFullScanBudget.secondSet}).To(HaveEach(false))
	})
})
