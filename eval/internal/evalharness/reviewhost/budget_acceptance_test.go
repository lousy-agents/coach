package reviewhost_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

// used is one agent process of a pilot block: the step it belongs to, its role, its turns and how it ended.
type used struct {
	step, role string
	turns      int64
	exit       string
}

// byStep puts a review and the fixes after it into one record.
func byStep(pilot []used) [][]used {
	var steps [][]used
	for _, process := range pilot {
		if process.role == "act" && len(steps) > 0 {
			steps[len(steps)-1] = append(steps[len(steps)-1], process)
			continue
		}
		steps = append(steps, []used{process})
	}
	return steps
}

// usedRecord is the record of a step whose processes used what is given.
func usedRecord(record reviewrecords.Record, repeat int, processes []used) reviewrecords.Record {
	template, gap := record.Processes[0], reviewrecords.Known[int64](1)
	record.Step, record.Repeat, record.Processes = processes[0].step, repeat, nil
	for _, process := range processes {
		next := template
		next.Role, next.Turns, next.Exit.Reason = process.role, reviewrecords.Known(process.turns), process.exit
		if process.role == "act" || process.role == "review_and_act" {
			next.PromptCacheGapMS = &gap
		}
		record.Processes = append(record.Processes, next)
		record.Exit = next.Exit
	}
	if processes[0].role == "author" {
		return record
	}
	if record.Step == "blind" {
		reviewer := "study_prompt"
		record.Reviewer = &reviewer
	}
	tree := record.Trees[0]
	tree.At = "review"
	record.Trees = append(record.Trees, tree)
	record.Findings = reviewrecords.Known([]reviewrecords.Finding{{At: record.StartedAt, Text: "{}"}})
	return record
}

var _ = Describe("The budget of an agent process", func() {
	var s *study
	var given map[string]reviewrun.Settings

	first := map[string]int{"author": 25, "review": 20, "act": 12, "review_and_act": 32}
	larger := map[string]int{"author": 38, "review": 30, "act": 18, "review_and_act": 48}

	BeforeEach(func() {
		s = newStudy()
		given = map[string]reviewrun.Settings{}
	})

	// night runs the pilot, whose two blocks use what is given, and then the confirmatory runs.
	night := func(pilot ...used) {
		GinkgoHelper()
		s.runner.RunBlock = func(_ context.Context, settings reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits), keep reviewhost.Keep) error {
			given[settings.Phase] = settings
			if settings.Phase != "pilot" || block.Task.ID == "ts-p1" {
				return keep(authorRecord(settings, block, s.now()))
			}
			for i, processes := range byStep(pilot) {
				if err := keep(usedRecord(authorRecord(settings, block, s.now()), i+1, processes)); err != nil {
					return err
				}
			}
			return nil
		}
		s.freezeOnce(nil)
		Expect(s.runner.Start(context.Background())).To(Succeed())
	}
	report := func() map[string]any {
		GinkgoHelper()
		var status map[string]any
		Expect(json.Unmarshal([]byte(s.published("status.json")), &status)).To(Succeed())
		return status["pilot_budget"].(map[string]any)
	}

	It("comes from the protocol, with the hard stop below the permission's (R53)", func() {
		night(used{"author", "author", 10, "completed"})
		for _, phase := range []string{"pilot", "confirmatory"} {
			Expect(given[phase].Steps).To(Equal(first))
			Expect(given[phase].Caps.Turns).To(Equal(50))
		}
	})

	It("never goes over the permission (R53)", func() {
		s.runner.Permission.Caps.TurnsPerRun = 45
		night(used{"author", "author", 10, "completed"})
		Expect(given["confirmatory"].Caps.Turns).To(Equal(45))
	})

	DescribeTable("grows for every role at once when the pilot shows that it was short (R53)", func(grows bool, pilot ...used) {
		night(pilot...)
		want, turns := first, 50
		if grows {
			want, turns = larger, 80
		}
		Expect(given["pilot"].Steps).To(Equal(first))
		Expect(given["confirmatory"].Steps).To(Equal(want))
		Expect(given["confirmatory"].Caps.Turns).To(Equal(turns))
		Expect(report()["larger"]).To(Equal(grows))
	},
		Entry("one process reached the hard stop", true, used{"blind", "review", 5, "completed"}, used{"blind", "act", 5, "turn_cap"}),
		Entry("one process went past 40 turns", true,
			used{"coach_tool", "review_and_act", 41, "completed"}, used{"author", "author", 1, "completed"}, used{"author", "author", 1, "completed"}),
		Entry("one process used exactly 40 turns", false,
			used{"coach_tool", "review_and_act", 40, "completed"}, used{"author", "author", 1, "completed"}, used{"author", "author", 1, "completed"}),
		Entry("more than three in ten ended at their stated budget", true,
			used{"blind", "review", 20, "completed"}, used{"blind", "act", 5, "completed"}),
		Entry("one turn less than stated", false,
			used{"blind", "review", 19, "completed"}, used{"blind", "act", 5, "completed"}),
		Entry("fewer than three in ten ended at their stated budget", false,
			used{"blind", "review", 20, "completed"}, used{"blind", "act", 5, "completed"}, used{"author", "author", 5, "completed"}),
		Entry("a session with the hook may also use the steps of a fix pass", false,
			used{"author_with_hook", "author", 36, "completed"}),
		Entry("a session with the hook that used those as well", true,
			used{"author_with_hook", "author", 37, "completed"}),
	)

	It("is reported for all pilot processes together, without an arm or a role (R53)", func() {
		night(used{"blind", "review", 20, "completed"}, used{"blind", "act", 41, "completed"})
		Expect(report()).To(Equal(map[string]any{"processes": 3.0, "at_stated": 2.0, "near_stop": 1.0, "larger": true}))
		Expect(s.published("status.json")).NotTo(ContainSubstring("blind"))
	})

	It("does not count a block that a fault broke (R53)", func() {
		tries := 0
		s.runner.PilotOnly = true
		s.runner.RunBlock = func(_ context.Context, settings reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits), keep reviewhost.Keep) error {
			record := authorRecord(settings, block, s.now())
			if tries++; tries == 1 {
				record.Processes[0].Turns = reviewrecords.Known[int64](45)
				return errors.Join(keep(record), &reviewrun.Broken{Step: "author", Reason: "harness_error", Cause: errors.New("outage")})
			}
			return keep(record)
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(report()).To(Equal(map[string]any{"processes": 2.0, "at_stated": 0.0, "near_stop": 0.0, "larger": false}))
	})

	It("is kept when the runner starts again after the pilot (R53)", func() {
		s.runner.PilotOnly = true
		s.runner.RunBlock = func(_ context.Context, settings reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits), keep reviewhost.Keep) error {
			given[settings.Phase] = settings
			record := authorRecord(settings, block, s.now())
			record.Processes[0].Turns = reviewrecords.Known[int64](45)
			return keep(record)
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		s.runner.PilotOnly = false
		s.freezeOnce(nil)
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(given["confirmatory"].Steps).To(Equal(larger))
	})

	DescribeTable("has to be in the protocol (R53)", func(change func(map[string]any)) {
		change(s.draft["budget"].(map[string]any))
		_, err := reviewhost.ParseProtocol(s.encode(s.draft))
		Expect(err).To(MatchError(ContainSubstring("budget")))
	},
		Entry("the hard stop", func(b map[string]any) { delete(b, "turns_per_run") }),
		Entry("the larger hard stop", func(b map[string]any) { b["larger"].(map[string]any)["turns_per_run"] = 0 }),
		Entry("a role's steps", func(b map[string]any) { delete(b["steps"].(map[string]any), "act") }),
		Entry("a role's larger steps", func(b map[string]any) { delete(b["larger"].(map[string]any)["steps"].(map[string]any), "act") }),
		Entry("the turns that count as near the stop", func(b map[string]any) { delete(b, "near_stop") }),
		Entry("the share that may end at the stated budget", func(b map[string]any) { delete(b, "most_at_stated") }),
	)

	It("is the same in the study's own draft (R53)", func() {
		data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", filepath.FromSlash(draftFile)))
		Expect(err).NotTo(HaveOccurred())
		draft, err := reviewhost.ParseProtocol(data)
		Expect(err).NotTo(HaveOccurred())
		Expect(draft.Budget.Steps).To(Equal(first))
		Expect(draft.Budget.TurnsPerRun).To(Equal(50))
		Expect(draft.Budget.Larger.Steps).To(Equal(larger))
		Expect(draft.Budget.Larger.TurnsPerRun).To(Equal(80))
	})
})
