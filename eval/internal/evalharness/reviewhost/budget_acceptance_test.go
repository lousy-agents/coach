package reviewhost_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewhost"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrecords"
	"github.com/lousy-agents/coach/eval/internal/evalharness/reviewrun"
)

// used is one agent process of a pilot block: the step it belongs to, its role, its replies and how it ended.
type used struct {
	step, role string
	replies    int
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

// replied gives a process so many replies of its main agent, and as many of a subagent. The CLI's own count of turns
// is another one, because it counts every tool result, and a reply can ask for several.
func replied(process reviewrecords.Process, replies int) reviewrecords.Process {
	process.Calls = []reviewrecords.Call{}
	for range replies {
		for _, agent := range []string{"main", "subagent"} {
			process.Calls = append(process.Calls, reviewrecords.Call{At: process.StartedAt, Model: "claude-opus-5-6", Agent: agent, Tokens: process.Usage[0].SessionTotal})
		}
	}
	process.Turns = reviewrecords.Known(int64(3*replies + 1))
	return process
}

// usedRecord is the record of a step whose processes used what is given.
func usedRecord(record reviewrecords.Record, repeat int, processes []used) reviewrecords.Record {
	template, gap := record.Processes[0], reviewrecords.Known[int64](1)
	record.Step, record.Repeat, record.Processes = processes[0].step, repeat, nil
	for _, process := range processes {
		next := template
		next.Role, next.Exit.Reason = process.role, process.exit
		next = replied(next, process.replies)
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
		s.runner.Permission.Caps.TurnsPerRun, s.runner.Permission.Caps.TokensPerRun = 45, 4_000_000
		night(used{"author", "author", 10, "completed"})
		Expect(given["confirmatory"].Caps.Turns).To(Equal(45))
		Expect(given["confirmatory"].Caps.Tokens).To(Equal(int64(4_000_000)))
	})

	DescribeTable("grows for every role at once when the pilot shows that it was short (R53)", func(grows bool, pilot ...used) {
		s.runner.Permission.Caps.TokensPerRun, s.runner.Permission.Caps.TimeoutSeconds = 10_000_000, 1800
		night(pilot...)
		want, turns, tokens := first, 50, int64(5_000_000)
		timeout := 20 * time.Minute
		if grows {
			want, turns, tokens = larger, 80, 10_000_000
			timeout = 30 * time.Minute
		}
		Expect(given["pilot"].Steps).To(Equal(first))
		Expect(given["confirmatory"].Steps).To(Equal(want))
		Expect(given["confirmatory"].Caps.Turns).To(Equal(turns))
		Expect(given["pilot"].Caps.Tokens).To(Equal(int64(5_000_000)))
		Expect(given["confirmatory"].Caps.Tokens).To(Equal(tokens))
		Expect(given["pilot"].Caps.Timeout).To(Equal(20 * time.Minute))
		Expect(given["confirmatory"].Caps.Timeout).To(Equal(timeout))
		Expect(report()["larger"]).To(Equal(grows))
	},
		Entry("one process reached the hard stop", true, used{"blind", "review", 5, "completed"}, used{"blind", "act", 5, "turn_cap"}),
		Entry("one process reached the limit of tokens", true, used{"blind", "review", 5, "completed"}, used{"blind", "act", 5, "token_cap"}),
		Entry("one process reached the limit of time", true, used{"blind", "review", 5, "completed"}, used{"blind", "act", 5, "timeout"}),
		Entry("one process went past 40 replies", true,
			used{"coach_tool", "review_and_act", 41, "completed"}, used{"author", "author", 1, "completed"}, used{"author", "author", 1, "completed"}),
		Entry("one process used exactly 40 replies", false,
			used{"coach_tool", "review_and_act", 40, "completed"}, used{"author", "author", 1, "completed"}, used{"author", "author", 1, "completed"}),
		Entry("more than three in ten ended at their stated budget", true,
			used{"blind", "review", 20, "completed"}, used{"blind", "act", 5, "completed"}),
		Entry("one reply less than stated", false,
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
				record.Processes[0] = replied(record.Processes[0], 45)
				return errors.Join(keep(record), &reviewrun.Broken{Step: "author", Reason: "harness_error", Cause: errors.New("outage")})
			}
			return keep(record)
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(report()).To(Equal(map[string]any{"processes": 2.0, "at_stated": 0.0, "near_stop": 0.0, "larger": false}))
	})

	It("counts a block at the moment that it notes the block as finished, so that no end of the runner counts it twice (R53)", func() {
		s.runner.PilotOnly = true
		var mu sync.Mutex
		var apart []string
		looks := 0
		s.runner.Now = func() time.Time {
			data, err := os.ReadFile(filepath.Join(s.home, "state", "state.json"))
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				var saved struct {
					Blocks map[string]map[string][]struct {
						Outcome string `json:"outcome"`
					} `json:"blocks"`
					Budget struct {
						Processes int `json:"processes"`
					} `json:"pilot_budget"`
				}
				if err := json.Unmarshal(data, &saved); err != nil {
					apart = append(apart, err.Error())
				}
				finished := 0
				for _, tries := range saved.Blocks["pilot"] {
					if tries[len(tries)-1].Outcome == "finished" {
						finished++
					}
				}
				// Each block has one process.
				if saved.Budget.Processes != finished {
					apart = append(apart, fmt.Sprintf("%d processes of %d finished blocks", saved.Budget.Processes, finished))
				}
				looks++
			}
			return s.now()
		}
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(apart).To(BeEmpty())
		Expect(looks).To(BeNumerically(">", 4))
	})

	It("is unknown after a pilot block that never finished, so no confirmatory run starts (R53)", func() {
		s.runner.RunBlock = func(_ context.Context, settings reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits), keep reviewhost.Keep) error {
			given[settings.Phase] = settings
			if block.Task.ID == "ts-p1" {
				return &reviewrun.Broken{Step: "author", Reason: "harness_error", Cause: errors.New("outage")}
			}
			return keep(authorRecord(settings, block, s.now()))
		}
		s.freezeOnce(nil)
		Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("pilot")))
		Expect(given).NotTo(HaveKey("confirmatory"))
		Expect(s.published("status.json")).To(ContainSubstring("pilot_unfinished"))
		Expect(s.runner.Start(context.Background())).To(MatchError(ContainSubstring("--fresh")), "the same command ends the same way")
	})

	It("is published with all that was used under the permission, which the rule for the size needs (R57)", func() {
		s.runner.PilotOnly = true
		Expect(s.runner.Start(context.Background())).To(Succeed())
		aside := filepath.Join(s.home, "earlier", "20270101-000000")
		Expect(os.MkdirAll(aside, 0o700)).To(Succeed())
		for _, name := range []string{"state", "records"} {
			Expect(os.Rename(filepath.Join(s.home, name), filepath.Join(aside, name))).To(Succeed())
		}
		trials := func() float64 {
			var status struct {
				Used struct {
					Trials float64 `json:"trials"`
				} `json:"used_under_permission"`
			}
			Expect(json.Unmarshal([]byte(s.published("status.json")), &status)).To(Succeed())
			return status.Used.Trials
		}
		once := trials()
		Expect(once).To(BeNumerically(">", 0))
		Expect(s.runner.Start(context.Background())).To(Succeed())
		Expect(trials()).To(Equal(2 * once))
	})

	It("is kept when the runner starts again after the pilot (R53)", func() {
		s.runner.PilotOnly = true
		s.runner.RunBlock = func(_ context.Context, settings reviewrun.Settings, block reviewrun.Block, _ func(reviewrun.Limits), keep reviewhost.Keep) error {
			given[settings.Phase] = settings
			record := authorRecord(settings, block, s.now())
			record.Processes[0] = replied(record.Processes[0], 45)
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
		Entry("the tokens of a process", func(b map[string]any) { delete(b, "tokens_per_run") }),
		Entry("the time of a process", func(b map[string]any) { delete(b, "timeout_seconds") }),
		Entry("the larger number of tokens", func(b map[string]any) { delete(b["larger"].(map[string]any), "tokens_per_run") }),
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
		Expect(draft.Budget.TokensPerRun).To(Equal(int64(5_000_000)))
		Expect(draft.Budget.TimeoutSeconds).To(Equal(1200))
		Expect(draft.Budget.Larger.TimeoutSeconds).To(Equal(1800))
		Expect(draft.Budget.NearStop).To(Equal(40))
		Expect(draft.Budget.MostAtStated).To(Equal(0.3))
		Expect(draft.Budget.Larger.Steps).To(Equal(larger))
		Expect(draft.Budget.Larger.TurnsPerRun).To(Equal(80))
		Expect(draft.Budget.Larger.TokensPerRun).To(Equal(int64(10_000_000)))
	})
})
