package reviewanalysis_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

var _ = Describe("the interval over tasks", func() {
	It("(R32) repeats the published interval for Student's sleep data", func() {
		// R's documentation of t.test: 95% interval 0.7001142 to 2.4598858 for the paired differences of `sleep`.
		interval := reviewanalysis.MeanInterval([]float64{1.2, 2.4, 1.3, 1.3, 0, 1, 1.8, 0.8, 4.6, 1.4}, 0.95, 0)

		Expect(interval.Estimate).To(BeNumerically("~", 1.58, 1e-9))
		Expect(interval.Low).To(BeNumerically("~", 0.7001142, 1e-6))
		Expect(interval.High).To(BeNumerically("~", 2.4598858, 1e-6))
	})

	It("(R32) is wider at the level corrected for three claims", func() {
		// With two values the t distribution is the Cauchy distribution, whose quantile is a tangent: tan(pi × (0.5 − 0.05/6)).
		interval := reviewanalysis.MeanInterval([]float64{0, 2}, 1-0.05/3, 0)

		Expect(interval.High - 1).To(BeNumerically("~", 38.1884593, 1e-6))
	})

	It("(R32) gives the ratio of means with an interval on the log scale", func() {
		// Worked apart from this code: 76 / 220, with the standard error of x/76 - y/220 on the log scale and t = 2.776445.
		interval, ok := reviewanalysis.RatioInterval([]float64{60, 90, 30, 120, 80}, []float64{200, 240, 100, 260, 300}, 0.95)

		Expect(ok).To(BeTrue())
		Expect(interval.Estimate).To(BeNumerically("~", 76.0/220, 1e-9))
		Expect(interval.Low).To(BeNumerically("~", 0.24857541502893038, 1e-6))
		Expect(interval.High).To(BeNumerically("~", 0.48009109413059775, 1e-6))
	})

	It("(R32) never has zero width when every task gave the same difference", func() {
		interval := reviewanalysis.MeanInterval([]float64{0.5, 0.5, 0.5, 0.5}, 0.95, 0.25)

		// As if one of the four tasks had differed by one planted problem in four: 3.182446 × 0.25 / 4.
		Expect(interval.High - 0.5).To(BeNumerically("~", 0.1989029, 1e-6))
	})

	DescribeTable("(R32) has no ratio interval when one cannot be computed", func(treatment, comparator []float64) {
		_, ok := reviewanalysis.RatioInterval(treatment, comparator, 0.95)
		Expect(ok).To(BeFalse())
	},
		Entry("a single task", []float64{1}, []float64{2}),
		Entry("a method that cost nothing in any task", []float64{0, 0, 0}, []float64{1, 2, 3}),
		Entry("a range without an end", []float64{900, -899, 0, -0.9}, []float64{1, 2, 3, 4}),
		Entry("a comparator that cost nothing in any task", []float64{1, 2, 3}, []float64{0, 0, 0}),
	)
})
