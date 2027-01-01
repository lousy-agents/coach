package reviewanalysis_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

var _ = Describe("the summary of one arm", func() {
	It("(R32) gives each rate with the counts behind it", func() {
		summary := reviewanalysis.Summarize(study(3, 2, 10, 100), coach)

		Expect(summary.Tasks).To(Equal(12))
		// Three of four named: p1 and p3 inside, p2 outside, so only p4 was missed.
		Expect(summary.Inside).To(Equal(reviewanalysis.Rate{Count: 0, Of: 24}))
		Expect(summary.Outside).To(Equal(reviewanalysis.Rate{Count: 12, Of: 24}))
		Expect(summary.GapRate).To(HaveValue(BeNumerically("~", 0.25, 1e-9)))
		Expect(summary.LeftAtEnd).To(Equal(reviewanalysis.Rate{Count: 12, Of: 48}))
		Expect(summary.ByClass).To(Equal(map[string]reviewanalysis.Rate{"dropped_error": {Count: 12, Of: 48}}))
	})

	It("(R32) counts only problems still there when the review started in their own rate", func() {
		blocks := study(3, 2, 10, 100)
		editArm(blocks, coach, func(_ int, result *reviewanalysis.Result) {
			result.Problems[3].AtReview = flag(false)
			result.Problems[2].AtReview = nil
		})
		Expect(reviewanalysis.Summarize(blocks, coach).StillThere).To(Equal(reviewanalysis.Rate{Count: 0, Of: 24}))
	})

	It("(R32) counts, by reason, the problems of which nobody knows whether they are still there", func() {
		blocks := study(3, 2, 10, 100)
		editArm(blocks, coach, func(task int, result *reviewanalysis.Result) {
			if task < 3 {
				result.Problems[0].AtEnd, result.Problems[0].EndUnknown = nil, "proof_broken"
			}
		})
		summary := reviewanalysis.Summarize(blocks, coach)
		Expect(summary.UnknownAtEnd).To(Equal(map[string]int{"proof_broken": 3}))
		Expect(summary.LeftAtEnd).To(Equal(reviewanalysis.Rate{Count: 12, Of: 45}))
	})

	It("(R32) keeps an unmeasured flag out of both counts", func() {
		blocks := study(3, 2, 10, 100)
		editArm(blocks, coach, func(task int, result *reviewanalysis.Result) {
			switch {
			case task == 0:
				result.Completed = nil
			default:
				result.Completed = flag(task%2 == 0)
			}
		})
		Expect(reviewanalysis.Summarize(blocks, coach).Completed).To(Equal(reviewanalysis.Rate{Count: 5, Of: 11}))
	})

	It("(R32) averages time and tokens over the tasks that have them, and says how many", func() {
		blocks := study(3, 2, 10, 100)
		editArm(blocks, blind, func(task int, result *reviewanalysis.Result) {
			result.Tokens = &reviewanalysis.Tokens{UncachedInput: 10, Output: float64(task)}
			if task > 1 {
				result.Tokens = nil
			}
		})
		summary := reviewanalysis.Summarize(blocks, blind)

		Expect(summary.MeanMilliseconds).To(HaveValue(BeNumerically("~", 100_000, 1e-6)))
		Expect(summary.TokenTasks).To(Equal(2))
		Expect(summary.MeanTokens).To(HaveValue(Equal(reviewanalysis.Tokens{UncachedInput: 10, Output: 0.5})))
	})

	It("(R32) lists how each run ended and what its findings pointed at", func() {
		blocks := study(3, 2, 10, 100)
		editArm(blocks, blind, func(task int, result *reviewanalysis.Result) {
			result.Exit = "completed"
			if task == 0 {
				result.Exit = "timeout"
			}
			result.Findings = reviewanalysis.Findings{Matched: 2, Unconfirmed: 1}
		})
		summary := reviewanalysis.Summarize(blocks, blind)

		Expect(summary.Exits).To(Equal(map[string]int{"completed": 11, "timeout": 1}))
		Expect(summary.Findings).To(Equal(reviewanalysis.Findings{Matched: 24, Unconfirmed: 12}))
	})
})
