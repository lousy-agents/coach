package modelstudy_test

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/modelstudy"
)

var _ = Describe("The decision after the trial", func() {
	// trial has both tasks in every cell. The arguments say whether Sonnet left the mutation and the layer problem.
	trial := func(mutationWithRules, layerWithRules, mutationWithout, layerWithout bool) []modelstudy.Session {
		var sessions []modelstudy.Session
		for _, task := range []string{"t1", "t2"} {
			sessions = append(sessions,
				session(task, "sonnet_rules", 1, state(mutationWithRules, layerWithRules, true, 10), modelstudy.State{}),
				session(task, "sonnet_no-rules", 1, state(mutationWithout, layerWithout, true, 10), modelstudy.State{}),
				session(task, "opus_no-rules", 1, state(false, true, false, 10), modelstudy.State{}),
				session(task, "opus_rules", 1, state(false, false, false, 10), modelstudy.State{}),
			)
		}
		return sessions
	}

	DescribeTable("picks the project's rules by the problems of Coach's kinds that Sonnet left (R67)",
		func(sessions []modelstudy.Session, cells []string, problemsLeft string) {
			decision, err := modelstudy.Decide(plan(), sessions)

			Expect(err).NotTo(HaveOccurred())
			Expect(decision.Cells).To(Equal(cells))
			Expect(decision.Questions).To(HaveKeyWithValue("problems_left", problemsLeft))
			Expect(decision.Questions).To(HaveKeyWithValue("complexity", "asked"))
		},
		Entry("enough with rules", trial(true, false, true, true), []string{"sonnet_rules", "opus_rules"}, "asked"),
		Entry("layers count with rules", trial(false, true, false, false), []string{"sonnet_rules", "opus_rules"}, "asked"),
		Entry("enough without rules only", trial(false, false, true, false), []string{"sonnet_no-rules", "opus_no-rules"}, "asked"),
		Entry("layers do not count without rules, and problems that Coach has no rule for never do", trial(false, false, false, true), []string{"sonnet_rules", "opus_rules"}, "dropped"),
	)

	It("drops a question that the main runs cannot answer even if all the spread were chance (R67)", func() {
		sessions := trial(true, false, false, false)
		sessions[0].Before.Quality.Cognitive = 1000

		decision, err := modelstudy.Decide(plan(), sessions)

		Expect(err).NotTo(HaveOccurred())
		Expect(decision.Questions).To(HaveKeyWithValue("complexity", "dropped"))
		Expect(decision.Spread["complexity"].SD).To(BeNumerically(">", decision.Spread["complexity"].Most))
	})

	It("is not made with a session missing or unmeasured (R67)", func() {
		sessions := trial(true, false, false, false)
		_, err := modelstudy.Decide(plan(), sessions[1:])
		Expect(err).To(MatchError(ContainSubstring("t1 in sonnet_rules")))

		sessions[0].Before.Problems[0].Left = nil
		_, err = modelstudy.Decide(plan(), sessions)
		Expect(err).To(MatchError(ContainSubstring("t1 in sonnet_rules")))
	})

	It("goes on without a task that lacks a session, if enough others have all of them, and names it (R67)", func() {
		three := plan()
		three.Trial.Tasks = []string{"t1", "t2", "t3"}

		decision, err := modelstudy.Decide(three, trial(true, false, false, false))

		Expect(err).NotTo(HaveOccurred())
		Expect(decision.LeftOut).To(HaveLen(1))
		Expect(decision.LeftOut[0]).To(ContainSubstring("t3 in"))
		Expect(decision.Left["sonnet_rules"]).To(Equal(modelstudy.Count{Left: 2, Of: 4}))
	})

	It("is not made when somebody measured what the hook changed (R67)", func() {
		sessions := trial(true, false, false, false)
		sessions[0].End = state(false, false, false, 1)

		_, err := modelstudy.Decide(plan(), sessions)

		Expect(err).To(MatchError(ContainSubstring("after the hook")))
	})
})
