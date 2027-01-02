package noshow_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("How a spec of this package times a run (#1503)", Serial, func() {
	const limit = 50 * time.Millisecond

	// stalling returns a run that takes longer than stall on the calls named, and the number of calls made.
	stalling := func(stall time.Duration, on ...int) (func(), *int) {
		calls := new(int)
		return func() {
			*calls++
			for _, call := range on {
				if call == *calls {
					time.Sleep(stall + 10*time.Millisecond)
				}
			}
		}, calls
	}

	DescribeTable("stays under its limit when the machine stalls in fewer than three runs",
		func(made int, on ...int) {
			run, calls := stalling(limit, on...)

			Expect(runTime(limit, run)).To(BeNumerically("<", limit))
			Expect(*calls).To(Equal(made))
		},
		Entry("with no stall, after one run", 1),
		Entry("with a stall in the first run, after a second", 2, 1),
		Entry("with a stall in the first two runs, after a third", 3, 1, 2),
	)

	It("fails a run that is slow every time, after three runs", func() {
		run, calls := stalling(limit, 1, 2, 3, 4)

		Expect(runTime(limit, run)).To(BeNumerically(">", limit))
		Expect(*calls).To(Equal(3))
	})

	It("reads the gap between two looks at the context the same way when one run stalls", func() {
		run, _ := stalling(longestCheckGap, 1)

		Expect(longestGap(func(context.Context) { run() })).To(BeNumerically("<", longestCheckGap))
	})

	It("fails a run that goes without a look every time", func() {
		run, _ := stalling(longestCheckGap, 1, 2, 3)

		Expect(longestGap(func(context.Context) { run() })).To(BeNumerically(">", longestCheckGap))
	})

	It("checks the result of a slow run that it goes on to replace", func() {
		run, calls := stalling(limit, 1)

		failures := InterceptGomegaFailures(func() {
			runTime(limit, run, func() { Expect(*calls).NotTo(Equal(1), "a wrong result in the first run") })
		})

		Expect(failures).To(ConsistOf(ContainSubstring("a wrong result in the first run")))
	})

	It("checks the result of a run with a long gap that it goes on to replace", func() {
		run, calls := stalling(longestCheckGap, 1)

		failures := InterceptGomegaFailures(func() {
			longestGap(func(context.Context) { run() }, func() { Expect(*calls).NotTo(Equal(1), "a wrong result in the first run") })
		})

		Expect(failures).To(ConsistOf(ContainSubstring("a wrong result in the first run")))
	})

	It("does not time the check", func() {
		slowCheck := func() { time.Sleep(limit + 10*time.Millisecond) }

		Expect(runTime(limit, func() {}, slowCheck)).To(BeNumerically("<", limit))
		Expect(longestGap(func(context.Context) {}, func() { time.Sleep(longestCheckGap) })).To(BeNumerically("<", longestCheckGap))
	})
})
