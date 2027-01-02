package reviewanalysis_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

// kindsOf gives each arm of every task one problem per class, inside coach's rules where the class says so.
func kindsOf(language string, classes []string, coachNames, blindNames func(class string) bool) []reviewanalysis.Block {
	insideRules := map[string]bool{"cognitive_complexity": true, "check_then_act": true}
	blocks := study(4, 2, 10, 100)
	for i := range blocks {
		blocks[i].Language = language
		for arm, names := range map[string]func(string) bool{coach: coachNames, blind: blindNames} {
			changed := blocks[i].Arms[arm]
			changed.Problems = nil
			for _, class := range classes {
				changed.Problems = append(changed.Problems, reviewanalysis.Problem{
					ID: class, Class: class, Inside: insideRules[class], NamedByPlace: names(class), NamedByCategory: names(class),
					AtReview: flag(true), AtEnd: flag(!names(class)),
				})
			}
			blocks[i].Arms[arm] = changed
		}
	}
	return blocks
}

func only(named ...string) func(string) bool {
	return func(class string) bool {
		for _, name := range named {
			if name == class {
				return true
			}
		}
		return false
	}
}

var _ = Describe("the gap rate weighted by how often each kind is fixed as a bug", func() {
	It("(R54) weights each kind by its share, however many of it were planted", func() {
		blocks := study(0, 0, 10, 100)[:2]
		problem := func(class string, named bool) reviewanalysis.Problem {
			return reviewanalysis.Problem{Class: class, NamedByPlace: named, AtEnd: flag(true)}
		}
		editArm(blocks, coach, func(task int, result *reviewanalysis.Result) {
			result.Problems = [][]reviewanalysis.Problem{
				{problem("wrong_boundary_condition_or_argument", false)},
				{problem("dropped_error", false), problem("dropped_error", true), problem("cognitive_complexity", false)},
			}[task]
		})
		editArm(blocks, blind, func(task int, result *reviewanalysis.Result) {
			result.Problems = [][]reviewanalysis.Problem{
				{problem("wrong_boundary_condition_or_argument", true)},
				{problem("dropped_error", false), problem("dropped_error", false), problem("cognitive_complexity", true)},
			}[task]
		})

		weighted := reviewanalysis.Describe(blocks, reviewanalysis.Pair{Treatment: coach, Comparator: blind}, noMatcherError).BugWeightedGapRate

		Expect(weighted.Treatment).To(BeNumerically("~", (31+4*0.5)/35, 1e-9))
		Expect(weighted.Comparator).To(BeNumerically("~", 4.0/35, 1e-9))
		Expect(weighted.Label).To(BeEmpty())
	})

	It("(R54) uses each language's own list", func() {
		classes := []string{"cognitive_complexity", "dropped_error", "shared_state_or_missing_await"}
		share := func(language string) float64 {
			return compare(kindsOf(language, classes, only("dropped_error"), only())).BugWeightedGapRate.Treatment
		}
		Expect(share("go")).To(BeNumerically("~", 8.0/12, 1e-9))
		Expect(share("typescript")).To(BeNumerically("~", 21.0/26, 1e-9))
	})

	DescribeTable("(R54) takes the verdict away when it points the other way", func(coachNames, blindNames func(string) bool) {
		gaps := compare(kindsOf("go", []string{"cognitive_complexity", "dropped_error", "shared_state_or_missing_await"}, coachNames, blindNames)).GapRate

		Expect(gaps.Label).To(Equal(reviewanalysis.ChecksDisagree))
		Expect(gaps.DisagreeingChecks).To(ConsistOf("bug_weighted_gap_rate"))
	},
		Entry("from Coach", only("cognitive_complexity"), only("dropped_error")),
		Entry("from the blind review", only("dropped_error"), only("cognitive_complexity")),
	)

	It("(R54) leaves the verdict when it points nowhere", func() {
		blocks := kindsOf("go", []string{"cognitive_complexity", "dropped_error"}, only("cognitive_complexity"), only())
		Expect(compare(blocks).GapRate.Label).To(Equal(reviewanalysis.Supported))
	})

	It("(R54) gives no verdict when no planted kind is on the list", func() {
		gaps := compare(kindsOf("go", []string{"cognitive_complexity", "unlisted"}, only("cognitive_complexity"), only())).GapRate
		Expect(gaps.DisagreeingChecks).To(ConsistOf("bug_weighted_gap_rate"))
	})
})
