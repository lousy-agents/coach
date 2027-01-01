package reviewanalysis_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

var _ = Describe("which problems each of two reviews found", func() {
	pair := reviewanalysis.Pair{Treatment: coach, Comparator: blind}
	problems := func(named string) []reviewanalysis.Problem {
		all := []reviewanalysis.Problem{}
		for i, id := range []string{"p1", "p2", "p3", "p4"} {
			needs := "one_function"
			if i > 1 {
				needs = "time_or_design"
			}
			all = append(all, reviewanalysis.Problem{ID: id, Class: "dropped_error", Inside: i%2 == 0, Needs: needs, NamedByPlace: named[i] == 'x', AtReview: flag(true), AtEnd: flag(true)})
		}
		return all
	}
	var blocks []reviewanalysis.Block
	BeforeEach(func() {
		blocks = study(0, 0, 10, 100)[:2]
		editArm(blocks, coach, func(task int, result *reviewanalysis.Result) {
			result.Problems = problems([]string{"xx--", "x---"}[task])
		})
		editArm(blocks, blind, func(task int, result *reviewanalysis.Result) {
			result.Problems = problems([]string{"x-x-", "---x"}[task])
		})
	})

	It("(R55) counts those found by both, by one alone and by neither", func() {
		Expect(reviewanalysis.Describe(blocks, pair, noMatcherError).Found).To(Equal(reviewanalysis.Overlap{Both: 1, OnlyTreatment: 2, OnlyComparator: 2, Neither: 3}))
	})

	It("(R55) compares the same problem, in whatever order the two list them", func() {
		editArm(blocks, blind, func(_ int, result *reviewanalysis.Result) {
			result.Problems[0], result.Problems[3] = result.Problems[3], result.Problems[0]
		})
		Expect(reviewanalysis.Describe(blocks, pair, noMatcherError).Found).To(Equal(reviewanalysis.Overlap{Both: 1, OnlyTreatment: 2, OnlyComparator: 2, Neither: 3}))
	})

	It("(R56) counts them apart by what it takes to find a problem", func() {
		Expect(reviewanalysis.Describe(blocks, pair, noMatcherError).FoundByNeed).To(Equal(map[string]reviewanalysis.Overlap{
			"one_function":   {Both: 1, OnlyTreatment: 2, Neither: 1},
			"time_or_design": {OnlyComparator: 2, Neither: 2},
		}))
	})

	It("(R56) has no such groups when the problems carry no label", func() {
		for _, arm := range []string{coach, blind} {
			editArm(blocks, arm, func(_ int, result *reviewanalysis.Result) {
				for i := range result.Problems {
					result.Problems[i].Needs = ""
				}
			})
		}
		Expect(reviewanalysis.Describe(blocks, pair, noMatcherError).FoundByNeed).To(BeEmpty())
	})
})
