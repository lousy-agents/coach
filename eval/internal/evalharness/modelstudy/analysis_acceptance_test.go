package modelstudy_test

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/modelstudy"
)

var _ = Describe("The analysis of the main runs", func() {
	// runs has every repeat of six tasks, with the same states in each.
	runs := func(sonnetBefore, sonnetEnd, opusBefore, opusEnd modelstudy.State) []modelstudy.Session {
		var sessions []modelstudy.Session
		for task := 1; task <= 6; task++ {
			for repeat := 1; repeat <= 3; repeat++ {
				name := fmt.Sprintf("t%d", task)
				sessions = append(sessions, session(name, "sonnet_rules", repeat, sonnetBefore, sonnetEnd), session(name, "opus_rules", repeat, opusBefore, opusEnd))
			}
		}
		return sessions
	}
	none, all := state(false, false, false, 10), state(true, true, true, 20)

	It("compares Sonnet with the hook with Opus before its hook (R68)", func() {
		got, err := modelstudy.Analyse(plan(), runs(all, none, none, all))

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Questions["problems_left"].Interval.Estimate).To(BeZero())
		Expect(got.Questions["problems_left"].Answer).To(Equal("same_level"))
		Expect(got.Questions["complexity"].Interval.Estimate).To(BeNumerically("~", 1))
		Expect(got.Questions["complexity"].Answer).To(Equal("same_level"))
		Expect(got.States["sonnet_rules"]["before"].ProblemsLeft).To(HaveValue(Equal(1.0)), "the cheaper model alone is always shown beside it")
	})

	It("says no when it is worse by more than the margin (R68)", func() {
		got, err := modelstudy.Analyse(plan(), runs(all, all, none, none))

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Questions["problems_left"].Answer).To(Equal("worse"))
		Expect(got.Questions["complexity"].Interval.Estimate).To(BeNumerically("~", 2))
		Expect(got.Questions["complexity"].Answer).To(Equal("worse"))
	})

	It("cannot tell when the interval includes the margin (R68)", func() {
		sessions := runs(none, none, none, none)
		for i := range sessions {
			if sessions[i].Task == "t1" && sessions[i].Cell == "sonnet_rules" {
				sessions[i].End = all
			}
		}

		got, err := modelstudy.Analyse(plan(), sessions)

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Questions["problems_left"].Answer).To(Equal("cannot_tell"))
	})

	It("leaves a task with too few repeats out of both models and names it (R68)", func() {
		sessions := runs(none, none, none, none)

		got, err := modelstudy.Analyse(plan(), sessions[4:])

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Questions["problems_left"].Tasks).To(Equal(5))
		Expect(got.Questions["problems_left"].LeftOut).To(ConsistOf("t1"))
	})

	It("does not count a problem that only the rules forbid in a project without them (R68)", func() {
		without := plan()
		without.Main.Cells = []string{"sonnet_no-rules", "opus_no-rules"}
		sessions := runs(state(false, true, false, 10), state(false, true, false, 10), none, none)
		for i := range sessions {
			sessions[i].Cell = map[string]string{"sonnet_rules": "sonnet_no-rules", "opus_rules": "opus_no-rules"}[sessions[i].Cell]
		}

		got, err := modelstudy.Analyse(without, sessions)

		Expect(err).NotTo(HaveOccurred())
		Expect(got.States["sonnet_no-rules"]["end"].ProblemsLeft).To(HaveValue(BeZero()))
		Expect(got.States["sonnet_no-rules"]["end"].NeedRulesLeft).To(HaveValue(Equal(1.0)))
	})

	It("counts what the hook took away and what it added (R68)", func() {
		got, err := modelstudy.Analyse(plan(), runs(all, none, none, state(true, false, false, 10)))

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Hook["sonnet_rules"].Fixed).To(Equal(54))
		Expect(got.Hook["opus_rules"].Added).To(Equal(18))
	})

	It("answers only the questions that the plan asks (R68)", func() {
		dropped := plan()
		dropped.Main.Questions["problems_left"] = "dropped"

		got, err := modelstudy.Analyse(dropped, runs(none, none, none, none))

		Expect(err).NotTo(HaveOccurred())
		Expect(got.Questions).NotTo(HaveKey("problems_left"))
	})

	It("names a session that could be measured only in part (R73)", func() {
		sessions := runs(none, none, none, none)
		sessions[0].End.Unmeasured = []string{"complexity: the code cannot be parsed"}

		made, err := modelstudy.Analyse(plan(), sessions)

		Expect(err).NotTo(HaveOccurred())
		first := sessions[0]
		Expect(made.PartlyMeasured).To(Equal([]modelstudy.LeftOut{{Session: fmt.Sprintf("%s_%s.%d", first.Task, first.Cell, first.Repeat), Reason: "end: complexity: the code cannot be parsed"}}))
	})

	DescribeTable("refuses a plan that would answer another question (R72)", func(change func(*modelstudy.Plan)) {
		wrong := plan()
		change(&wrong)

		_, err := modelstudy.Analyse(wrong, runs(none, none, none, none))

		Expect(err).To(HaveOccurred())
	},
		Entry("the models swapped", func(p *modelstudy.Plan) { p.Main.Cells = []string{"opus_rules", "sonnet_rules"} }),
		Entry("two settings of the rules", func(p *modelstudy.Plan) { p.Main.Cells = []string{"sonnet_rules", "opus_no-rules"} }),
		Entry("a question that is not named", func(p *modelstudy.Plan) { delete(p.Main.Questions, "complexity") }),
		Entry("a question that is undecided", func(p *modelstudy.Plan) { p.Main.Questions["complexity"] = "undecided" }),
	)
})
