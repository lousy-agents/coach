package reviewanalysis_test

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewanalysis"
)

const (
	coach = "coach_tool"
	blind = "blind"
)

func number(value float64) *float64 { return &value }
func flag(value bool) *bool         { return &value }

// result is an arm that named the first `named` of four planted problems, two inside and two outside, left the others
// in the code, and cost the given seconds and tokens.
func result(named int, seconds, tokens float64) reviewanalysis.Result {
	problems := []reviewanalysis.Problem{}
	for i := range 4 {
		reported := i < named
		problems = append(problems, reviewanalysis.Problem{
			ID: fmt.Sprintf("p%d", i+1), Class: "dropped_error", Inside: i%2 == 0,
			NamedByPlace: reported, NamedByCategory: reported, AtReview: flag(true), AtEnd: flag(!reported),
		})
	}
	return reviewanalysis.Result{
		Milliseconds: number(seconds * 1000), UncachedTokens: number(tokens), TotalTokens: number(tokens * 3), Problems: problems,
	}
}

// study is twelve tasks, eight synthetic, in which each arm varies a little from task to task.
func study(coachNames, blindNames int, coachCost, blindCost float64) []reviewanalysis.Block {
	blocks := []reviewanalysis.Block{}
	for i := range 12 {
		origin := "synthetic"
		if i >= 8 {
			origin = "real_commit"
		}
		vary := 1 + float64(i%4)/20
		blocks = append(blocks, reviewanalysis.Block{
			Task: fmt.Sprintf("task-%02d", i+1), Language: "go", Origin: origin,
			Arms: map[string]reviewanalysis.Result{
				coach: result(coachNames, coachCost*vary, coachCost*1000*vary),
				blind: result(blindNames, blindCost, blindCost*1000),
			},
		})
	}
	return blocks
}

func compare(blocks []reviewanalysis.Block) reviewanalysis.Comparison {
	return reviewanalysis.Compare(blocks, reviewanalysis.Pair{Treatment: coach, Comparator: blind}, nil)
}

func editArm(blocks []reviewanalysis.Block, arm string, edit func(task int, result *reviewanalysis.Result)) []reviewanalysis.Block {
	for i, block := range blocks {
		changed := block.Arms[arm]
		edit(i, &changed)
		block.Arms[arm] = changed
	}
	return blocks
}

var _ = Describe("the labels of the three primary claims", func() {
	It("(R32) supports a claim when the corrected interval lies wholly on Coach's side", func() {
		comparison := compare(study(4, 2, 10, 100))

		for _, claim := range []reviewanalysis.Claim{comparison.Speed, comparison.Tokens, comparison.GapRate} {
			Expect(claim.Label).To(Equal(reviewanalysis.Supported))
			Expect(claim.DisagreeingChecks).To(BeEmpty())
			Expect(claim.Tasks).To(Equal(12))
		}
		Expect(comparison.GapRate.Treatment).To(BeNumerically("~", 0, 1e-9))
		Expect(comparison.GapRate.Comparator).To(BeNumerically("~", 0.5, 1e-9))
		Expect(comparison.Hypothesis).To(Equal(reviewanalysis.Supported))
	})

	It("(R32) refutes a claim when the interval lies wholly on the blind review's side", func() {
		comparison := compare(study(2, 4, 100, 10))

		Expect(comparison.Speed.Label).To(Equal(reviewanalysis.Refuted))
		Expect(comparison.Tokens.Label).To(Equal(reviewanalysis.Refuted))
		Expect(comparison.GapRate.Label).To(Equal(reviewanalysis.Refuted))
		Expect(comparison.Hypothesis).To(Equal(reviewanalysis.Refuted))
	})

	It("(R32) refutes the hypothesis when only one claim is refuted", func() {
		comparison := compare(study(2, 4, 10, 100))

		Expect(comparison.Speed.Label).To(Equal(reviewanalysis.Supported))
		Expect(comparison.GapRate.Label).To(Equal(reviewanalysis.Refuted))
		Expect(comparison.Hypothesis).To(Equal(reviewanalysis.Refuted))
	})

	It("(R32) calls a difference that includes zero too close, and still gives the numbers", func() {
		blocks := editArm(study(2, 2, 100, 100), coach, func(task int, result *reviewanalysis.Result) {
			factor := []float64{0.7, 1.35}[task%2]
			*result.Milliseconds *= factor
			*result.UncachedTokens *= factor
			*result.TotalTokens *= factor
		})
		comparison := compare(blocks)

		Expect(comparison.Speed.Label).To(Equal(reviewanalysis.TooClose))
		Expect(comparison.GapRate.Label).To(Equal(reviewanalysis.TooClose))
		Expect(comparison.GapRate.Corrected.High).To(BeNumerically(">", 0))
		Expect(comparison.Hypothesis).To(Equal(reviewanalysis.Inconclusive))
	})

	DescribeTable("(R32) says which check disagrees, one check at a time", func(change func([]reviewanalysis.Block), claim func(reviewanalysis.Comparison) reviewanalysis.Claim, check string) {
		blocks := study(4, 2, 10, 100)
		change(blocks)
		got := claim(compare(blocks))

		Expect(got.Label).To(Equal(reviewanalysis.ChecksDisagree))
		Expect(got.DisagreeingChecks).To(ConsistOf(check))
	},
		Entry("the total with cached reads", func(blocks []reviewanalysis.Block) {
			editArm(blocks, coach, func(_ int, result *reviewanalysis.Result) { result.TotalTokens = number(900_000) })
		}, tokenClaim, "added_total_tokens"),
		Entry("the category as well as the place", func(blocks []reviewanalysis.Block) {
			editArm(blocks, coach, func(_ int, result *reviewanalysis.Result) {
				for i := range result.Problems {
					result.Problems[i].NamedByCategory = i < 2
				}
			})
		}, gapClaim, "place_and_category"),
		Entry("the direction of the problems left", func(blocks []reviewanalysis.Block) {
			editArm(blocks, coach, func(_ int, result *reviewanalysis.Result) {
				for i := range result.Problems {
					result.Problems[i].AtEnd = flag(true)
				}
			})
		}, gapClaim, "problems_left"),
		Entry("the direction in real commits", func(blocks []reviewanalysis.Block) {
			editArm(blocks[8:], coach, func(_ int, result *reviewanalysis.Result) { result.Milliseconds = number(5_000) })
			editArm(blocks[8:], blind, func(_ int, result *reviewanalysis.Result) { result.Milliseconds = number(4_000) })
		}, speedClaim, "task_source"),
	)

	It("(R32) compares the label after correcting for the matcher's error in each arm", func() {
		blocks := study(4, 2, 10, 100)
		wrong := map[string]reviewanalysis.MatcherError{coach: {WrongMatch: 0.5}, blind: {}}
		claim := reviewanalysis.Compare(blocks, reviewanalysis.Pair{Treatment: coach, Comparator: blind}, wrong).GapRate

		Expect(claim.Label).To(Equal(reviewanalysis.ChecksDisagree))
		Expect(claim.DisagreeingChecks).To(ConsistOf("matcher_error"))
	})

	It("(R32) needs no check when the difference is too close anyway", func() {
		blocks := editArm(study(2, 2, 10, 100), coach, func(_ int, result *reviewanalysis.Result) {
			for i := range result.Problems {
				result.Problems[i].NamedByCategory = false
			}
		})
		Expect(compare(blocks).GapRate.Label).To(Equal(reviewanalysis.TooClose))
	})
})

var _ = Describe("what goes into a claim", func() {
	It("(R32) weighs problems inside and outside Coach's rules equally in a task with unequal numbers", func() {
		blocks := study(4, 4, 10, 100)
		for i := range blocks {
			arm := blocks[i].Arms[coach]
			// One inside problem, named, and three outside, missed.
			for j := range arm.Problems {
				arm.Problems[j].Inside, arm.Problems[j].NamedByPlace = j == 0, j == 0
			}
		}
		Expect(compare(blocks).GapRate.Treatment).To(BeNumerically("~", 0.5, 1e-9))
	})

	It("(R32) counts a task without planted problems for speed and tokens only", func() {
		blocks := study(4, 2, 10, 100)
		for arm, result := range blocks[0].Arms {
			result.Problems = nil
			blocks[0].Arms[arm] = result
		}
		comparison := compare(blocks)

		Expect(comparison.Speed.Tasks).To(Equal(12))
		Expect(comparison.GapRate.Tasks).To(Equal(11))
		Expect(comparison.GapRate.LeftOut).To(BeEmpty())
	})

	It("(R32) leaves out a task whose measurement is unknown, and lists it", func() {
		blocks := study(4, 2, 10, 100)
		editArm(blocks[:1], coach, func(_ int, result *reviewanalysis.Result) { result.UncachedTokens = nil })
		comparison := compare(blocks)

		Expect(comparison.Tokens.Tasks).To(Equal(11))
		Expect(comparison.Tokens.LeftOut).To(Equal([]string{"task-01"}))
		Expect(comparison.Tokens.Label).To(Equal(reviewanalysis.Supported))
		Expect(comparison.Speed.LeftOut).To(BeEmpty())
	})

	It("(R32) gives no verdict when more than one task in ten has no measurement", func() {
		blocks := study(4, 2, 10, 100)
		editArm(blocks[:2], coach, func(_ int, result *reviewanalysis.Result) { result.UncachedTokens = nil })
		claim := compare(blocks).Tokens

		Expect(claim.Label).To(Equal(reviewanalysis.ChecksDisagree))
		Expect(claim.DisagreeingChecks).To(ConsistOf("missing_measurements"))
	})

	It("(R32) gives the share of inside problems at which both would miss equally many", func() {
		blocks := study(2, 2, 10, 100)
		for i := range blocks {
			for j := range 4 {
				inside := j%2 == 0
				blocks[i].Arms[coach].Problems[j].NamedByPlace = inside
				// The blind review names one of the two problems of each kind.
				blocks[i].Arms[blind].Problems[j].NamedByPlace = j < 2
			}
		}
		comparison := compare(blocks)

		Expect(comparison.InsideGapRate.Corrected.Estimate).To(BeNumerically("~", -0.5, 1e-9))
		Expect(comparison.OutsideGapRate.Corrected.Estimate).To(BeNumerically("~", 0.5, 1e-9))
		Expect(comparison.BreakEvenInsideShare).To(HaveValue(BeNumerically("~", 0.5, 1e-9)))
	})

	It("(R32) gives no such share when one method misses more of both kinds", func() {
		Expect(compare(study(4, 1, 10, 100)).BreakEvenInsideShare).To(BeNil())
	})
})

func speedClaim(comparison reviewanalysis.Comparison) reviewanalysis.Claim { return comparison.Speed }
func tokenClaim(comparison reviewanalysis.Comparison) reviewanalysis.Claim { return comparison.Tokens }
func gapClaim(comparison reviewanalysis.Comparison) reviewanalysis.Claim   { return comparison.GapRate }
