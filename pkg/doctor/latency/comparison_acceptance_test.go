package latency_test

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("the verdict on a call's times beside those of the commit before", func() {
	const before = 10 * time.Millisecond
	beside := func(median time.Duration) comparison {
		return comparison{"a full scan", runsOf(before, timedRuns), runsOf(median, timedRuns)}
	}
	accepts := func(call string, times float64) []acceptedSlowdown {
		return []acceptedSlowdown{{Call: call, Times: times, Reason: "#1"}}
	}

	DescribeTable("fails above one and a half times, or above what the change accepts", func(median time.Duration, accepted []acceptedSlowdown, tooSlow bool) {
		Expect(beside(median).isTooSlow(accepted)).To(Equal(tooSlow))
	},
		Entry("faster passes", before/2, nil, false),
		Entry("one and a half times passes", before*3/2, nil, false),
		Entry("just over it fails", before*3/2+1, nil, true),
		Entry("just over it passes when the change accepts it", before*3/2+1, accepts("a full scan", 2), false),
		Entry("over what the change accepts fails", before*2+1, accepts("a full scan", 2), true),
		Entry("what the change accepts for another call counts for nothing", before*3/2+1, accepts("a pending edit", 2), true),
	)

	It("rests on the medians, so slow runs below half of them fail nothing", func() {
		mostlyAsBefore := append(runsOf(before, 11), runsOf(time.Second, 9)...)

		Expect(comparison{"a full scan", runsOf(before, timedRuns), mostlyAsBefore}.isTooSlow(nil)).To(BeFalse())
	})

	It("gives the entry that accepts the slowdown, which lets the same times pass once its reason is filled in", func() {
		slower := beside(18 * time.Millisecond)

		accepted, err := parseAcceptedSlowdowns([]byte("[" + slower.entry(nil) + "]"))

		Expect(err).NotTo(HaveOccurred())
		Expect(problemsWith(accepted, []timedCall{{name: "a full scan"}})).To(ConsistOf(ContainSubstring("placeholder")))
		Expect(slower.isTooSlow(accepted)).To(BeFalse())
	})

	It("gives an entry that still counts when an earlier change accepted as much", func() {
		slower := beside(18 * time.Millisecond)
		earlier, err := parseAcceptedSlowdowns([]byte("[" + slower.entry(nil) + "]"))
		Expect(err).NotTo(HaveOccurred())

		again, err := parseAcceptedSlowdowns([]byte("[" + slower.entry(earlier) + "]"))

		Expect(err).NotTo(HaveOccurred())
		Expect(newlyAccepted(again, earlier)).To(HaveLen(1))
	})
})
